package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/uselagoon/build-deploy-tool/internal/collector"
	generator "github.com/uselagoon/build-deploy-tool/internal/generator"
	"github.com/uselagoon/build-deploy-tool/internal/helpers"
	"github.com/uselagoon/build-deploy-tool/internal/k8s"
	"github.com/uselagoon/build-deploy-tool/internal/templating"
	corev1 "k8s.io/api/core/v1"
)

var migrateDBaaS = &cobra.Command{
	Use:     "dbaas",
	Aliases: []string{"db"},
	Short:   "Migrate DBaaS Consumer to DatabaseRequest",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := k8s.NewClient()
		if err != nil {
			return err
		}
		// create a collector
		col := collector.NewCollector(client)
		namespace := helpers.GetEnv("NAMESPACE", "", false)
		namespace, err = helpers.GetNamespace(namespace, "/var/run/secrets/kubernetes.io/serviceaccount/namespace")
		if err != nil {
			return err
		}
		if namespace == "" {
			return fmt.Errorf("unable to detect namespace")
		}

		generator, err := GenerateInput(*rootCmd, false)
		if err != nil {
			return err
		}
		return MigrateDBaaS(col, generator, namespace)
	},
}

func init() {
	templateCmd.AddCommand(migrateDBaaS)
}

func MigrateDBaaS(c *collector.Collector, g generator.GeneratorInput, namespace string) error {
	ctx := context.Background()
	mariadbConsumers, err := c.CollectMariaDBConsumers(ctx, namespace)
	if err != nil {
		// handle if consumer crds not installed
		if !strings.Contains(err.Error(), "no matches for kind") {
			fmt.Fprintln(os.Stderr, err)
			return err
		}
	}
	mongoConsumers, err := c.CollectMongoDBConsumers(ctx, namespace)
	if err != nil {
		// handle if consumer crds not installed
		if !strings.Contains(err.Error(), "no matches for kind") {
			fmt.Fprintln(os.Stderr, err)
			return err
		}
	}
	postgresConsumers, err := c.CollectPostgreSQLConsumers(ctx, namespace)
	if err != nil {
		// handle if consumer crds not installed
		if !strings.Contains(err.Error(), "no matches for kind") {
			fmt.Fprintln(os.Stderr, err)
			return err
		}
	}
	g.DBaaSConsumers = generator.DBaaSConsumers{
		MariaDB:    mariadbConsumers.Items,
		MongoDB:    mongoConsumers.Items,
		PostgreSQL: postgresConsumers.Items,
	}
	lagoonBuild, err := generator.NewGenerator(
		g,
	)
	if err != nil {
		return err
	}
	savedTemplates := g.SavedTemplatesPath

	secrets := []corev1.Secret{}
	for _, consumer := range mariadbConsumers.Items {
		secret, err := templating.GenerateDBaaSV2SeedSecret(
			fmt.Sprintf("%s-seed", consumer.Name),
			consumer.Spec.Consumer.Database,
			consumer.Spec.Consumer.Password,
			consumer.Spec.Consumer.Username,
			consumer.Spec.Provider.Hostname,
			consumer.Spec.Provider.Port,
			*lagoonBuild.BuildValues,
		)
		if err != nil {
			return fmt.Errorf("couldn't generate template: %v", err)
		}
		secrets = append(secrets, secret)
	}
	for _, secret := range secrets {
		templateBytes, err := templating.TemplateSecret(secret)
		if err != nil {
			return fmt.Errorf("couldn't generate template: %v", err)
		}
		if len(templateBytes) > 0 {
			if g.Debug {
				fmt.Printf("Templating dbaas seed secret %s\n", fmt.Sprintf("%s/%s-secret.yaml", savedTemplates, secret.Name))
			}
			helpers.WriteTemplateFile(fmt.Sprintf("%s/%s-secret.yaml", savedTemplates, secret.Name), templateBytes)
		}
	}

	// generate the templates
	dbreqs, err := templating.GenerateDBaaSV2Template(*lagoonBuild.BuildValues)
	if err != nil {
		return fmt.Errorf("couldn't generate template: %v", err)
	}
	for _, db := range *dbreqs {
		templateBytes, err := templating.TemplateDBaaSRequest(&db)
		if err != nil {
			return fmt.Errorf("couldn't generate template: %v", err)
		}
		if g.Debug {
			fmt.Printf("Templating dbaas request manifests %s\n", fmt.Sprintf("%s/%s-databaserequest.yaml", savedTemplates, db.Name))
		}
		helpers.WriteTemplateFile(fmt.Sprintf("%s/%s-databaserequest.yaml", savedTemplates, db.Name), templateBytes)
	}
	return nil
}
