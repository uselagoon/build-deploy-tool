package cleanup

import (
	"context"
	"fmt"
	"time"

	mariadbv1 "github.com/amazeeio/dbaas-operator/apis/mariadb/v1"
	mongodbv1 "github.com/amazeeio/dbaas-operator/apis/mongodb/v1"
	postgresv1 "github.com/amazeeio/dbaas-operator/apis/postgres/v1"
	"github.com/uselagoon/build-deploy-tool/internal/collector"
	"github.com/uselagoon/build-deploy-tool/internal/generator"
	"github.com/uselagoon/build-deploy-tool/internal/identify"
	k8serrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/util/wait"
	client "sigs.k8s.io/controller-runtime/pkg/client"
)

func RunCleanup(c *collector.Collector, gen generator.GeneratorInput, performDeletion bool) ([]string, []string, []string, []string, []string, []string, []string, error) {
	_, mariadbDelete, mongodbDelete, postgresqlDelete, depDelete, volDelete, servDelete, middlewareDelete, state, err := identify.GetCurrentState(c, gen)
	if err != nil {
		return nil, nil, nil, nil, nil, nil, nil, err
	}
	middlewareToDelete := []string{}
	// always cleanup any unused middlewares
	if len(middlewareDelete) > 0 {
		ctx := context.Background()
		for _, i := range middlewareDelete {
			if err := c.Client.Delete(ctx, &i); err != nil {
				fmt.Printf("!! Error removing middleware %s\n", i.Name)
			} else {
				middlewareToDelete = append(middlewareToDelete, i.Name)
			}

		}
	}
	// always remove old consumers that have been migrated to a databaserequest, the no-drop-database label
	// is only added once the databaserequest is ready, and prevents the operator dropping the database
	removeMigratedConsumers(context.Background(), c.Client, state, mariadbDelete, mongodbDelete, postgresqlDelete)
	// now deal with services
	if len(mariadbDelete) > 0 || len(mongodbDelete) > 0 || len(postgresqlDelete) > 0 || len(depDelete) > 0 || len(volDelete) > 0 || len(servDelete) > 0 {
		fmt.Println(`>> Lagoon detected services or volumes that have been removed from the docker-compose file`)
		if !performDeletion {
			fmt.Println(`> If you no longer need these services, you can instruct Lagoon to remove it from the environment by setting the following variable
  'LAGOON_FEATURE_FLAG_CLEANUP_REMOVED_LAGOON_SERVICES=enabled' as a GLOBAL scoped variable to this environment or project.
  Removing unused resources will result in the services and any data they had being deleted.
  Ensure your application is no longer configured to use these resources before removing them.
  If you're not sure, contact your support team with a link to this build.`)
		} else {
			fmt.Println(`> The flag 'LAGOON_FEATURE_FLAG_CLEANUP_REMOVED_LAGOON_SERVICES' is enabled.
  Resources that were removed from the docker-compose file will now be removed from the environment.
  The services and any data they had will be deleted.
  You should remove this variable if you don't want services to be removed automatically in the future.`)
		}
		fmt.Println(`> Future releases of Lagoon may remove services automatically, you should ensure that your services are up always up to date if you see this warning."`)

		var mariaDBToDelete, mongoDBToDelete, postgresToDelete, volumesToDelete, servicesToDelete, deploymentsToDelete []string
		ctx := context.Background()
		for _, i := range depDelete {
			deploymentsToDelete = append(deploymentsToDelete, i.Name)
			if performDeletion {
				fmt.Printf(">> Removing deployment %s\n", i.Name)
				if err := c.Client.Delete(ctx, &i); err != nil {
					fmt.Printf("!! Error removing deployment %s\n", i.Name)
				}
				if err := pollDeleted(ctx, c.Client, client.ObjectKeyFromObject(&i), &i); err != nil {
					fmt.Printf("!! Error removing deployment %s\n", i.Name)
				}
			} else {
				fmt.Printf(">> Would remove deployment %s\n", i.Name)
			}
		}
		for _, i := range volDelete {
			volumesToDelete = append(volumesToDelete, i.Name)
			if performDeletion {
				fmt.Printf(">> Removing volume %s\n", i.Name)
				if err := c.Client.Delete(ctx, &i); err != nil {
					fmt.Printf("!! Error removing volume %s\n", i.Name)
				}
				if err := pollDeleted(ctx, c.Client, client.ObjectKeyFromObject(&i), &i); err != nil {
					fmt.Printf("!! Error removing volume %s\n", i.Name)
				}
			} else {
				fmt.Printf(">> Would remove volume %s\n", i.Name)
			}
		}
		for _, i := range servDelete {
			servicesToDelete = append(servicesToDelete, i.Name)
			if performDeletion {
				fmt.Printf(">> Removing service %s\n", i.Name)
				if err := c.Client.Delete(ctx, &i); err != nil {
					fmt.Printf("!! Error removing service %s\n", i.Name)
				}
				if err := pollDeleted(ctx, c.Client, client.ObjectKeyFromObject(&i), &i); err != nil {
					fmt.Printf("!! Error removing service %s\n", i.Name)
				}
			} else {
				fmt.Printf(">> Would remove service %s\n", i.Name)
			}
		}
		for _, i := range mariadbDelete {
			mariaDBToDelete = append(mariaDBToDelete, i.Name)
			if performDeletion {
				fmt.Printf(">> Removing mariadb consumer %s\n", i.Name)
				if err := c.Client.Delete(ctx, &i); err != nil {
					fmt.Printf("!! Error removing mariadb consumer %s\n", i.Name)
				}
				if err := pollDeleted(ctx, c.Client, client.ObjectKeyFromObject(&i), &i); err != nil {
					fmt.Printf("!! Error removing mariadb consumer %s\n", i.Name)
				}
				err := removePreBackupPod(ctx, c.Client, state, i.Name)
				if err != nil {
					fmt.Printf("!! Error removing prebackuppod for mariadb consumer %s\n", i.Name)
				}
			} else {
				fmt.Printf(">> Would remove mariadb consumer %s and associated components\n", i.Name)
			}
		}
		for _, i := range mongodbDelete {
			mongoDBToDelete = append(mongoDBToDelete, i.Name)
			if performDeletion {
				fmt.Printf(">> Removing mongodb consumer %s\n", i.Name)
				if err := c.Client.Delete(ctx, &i); err != nil {
					fmt.Printf("!! Error removing mongodb consumer %s\n", i.Name)
				}
				if err := pollDeleted(ctx, c.Client, client.ObjectKeyFromObject(&i), &i); err != nil {
					fmt.Printf("!! Error removing mongodb consume %s\n", i.Name)
				}
				err := removePreBackupPod(ctx, c.Client, state, i.Name)
				if err != nil {
					fmt.Printf("!! Error removing prebackuppod for mongodb consumer %s\n", i.Name)
				}
			} else {
				fmt.Printf(">> Would remove mongodb consumer %s and associated components\n", i.Name)
			}
		}
		for _, i := range postgresqlDelete {
			postgresToDelete = append(postgresToDelete, i.Name)
			if performDeletion {
				fmt.Printf(">> Removing postgresql consumer %s\n", i.Name)
				if err := c.Client.Delete(ctx, &i); err != nil {
					fmt.Printf("!! Error removing postgresql consumer %s\n", i.Name)
				}
				if err := pollDeleted(ctx, c.Client, client.ObjectKeyFromObject(&i), &i); err != nil {
					fmt.Printf("!! Error removing postgresql consumer %s\n", i.Name)
				}
				err := removePreBackupPod(ctx, c.Client, state, i.Name)
				if err != nil {
					fmt.Printf("!! Error removing prebackuppod for postgresql consumer %s\n", i.Name)
				}
			} else {
				fmt.Printf(">> Would remove postgresql consumer %s and associated components\n", i.Name)
			}
		}
		return mariaDBToDelete, mongoDBToDelete, postgresToDelete, deploymentsToDelete, volumesToDelete, servicesToDelete, middlewareToDelete, nil
	} else {
		return nil, nil, nil, nil, nil, nil, middlewareToDelete, nil
	}
}

func removePreBackupPod(ctx context.Context, c client.Client, state *collector.LagoonEnvState, name string) error {
	for _, pbp := range state.PreBackupPodsV1.Items {
		if pbp.Name == fmt.Sprintf("%s-prebackuppod", name) {
			fmt.Printf(">> Removing prebackuppod %s\n", name)
			if err := c.Delete(ctx, &pbp); err != nil {
				return err
			}
			if err := pollDeleted(ctx, c, client.ObjectKeyFromObject(&pbp), &pbp); err != nil {
				fmt.Printf("!! Error removing prebackuppod for consumer %s\n", pbp.Name)
			}
		}
	}
	for _, pbp := range state.PreBackupPodsV1Alpha1.Items {
		if pbp.Name == fmt.Sprintf("%s-prebackuppod", name) {
			fmt.Printf(">> Removing prebackuppod %s\n", name)
			if err := c.Delete(ctx, &pbp); err != nil {
				return err
			}
			if err := pollDeleted(ctx, c, client.ObjectKeyFromObject(&pbp), &pbp); err != nil {
				fmt.Printf("!! Error removing prebackuppod for consumer %s\n", pbp.Name)
			}
		}
	}
	return nil
}

func pollDeleted(ctx context.Context, c client.Client, objKey client.ObjectKey, obj client.Object) error {
	err := wait.PollUntilContextTimeout(ctx, time.Second, 90*time.Second, true, func(context.Context) (bool, error) {
		err := c.Get(ctx, objKey, obj)
		if k8serrors.IsNotFound(err) {
			return true, nil // Object is gone, stop polling successfully
		}
		if err != nil {
			return false, err // An unexpected error occurred
		}
		return false, nil // Object still exists, continue polling
	})
	if err != nil {
		// Handle timeout or unexpected error during polling
		return err
	}
	return nil
}

const noDropDatabaseLabel = "dbaas.amazee.io/no-drop-database"

func removeMigratedConsumers(
	ctx context.Context,
	c client.Client,
	state *collector.LagoonEnvState,
	mariadbDelete []mariadbv1.MariaDBConsumer,
	mongodbDelete []mongodbv1.MongoDBConsumer,
	postgresqlDelete []postgresv1.PostgreSQLConsumer,
) {
	handled := map[string]bool{}
	for _, i := range mariadbDelete {
		handled["mariadb/"+i.Name] = true
	}
	for _, i := range mongodbDelete {
		handled["mongodb/"+i.Name] = true
	}
	for _, i := range postgresqlDelete {
		handled["postgres/"+i.Name] = true
	}
	remove := func(kind string, obj client.Object) {
		if obj.GetLabels()[noDropDatabaseLabel] != "true" || handled[kind+"/"+obj.GetName()] {
			return
		}
		fmt.Printf(">> Removing migrated %s consumer %s\n", kind, obj.GetName())
		if err := c.Delete(ctx, obj); err != nil && !k8serrors.IsNotFound(err) {
			fmt.Printf("!! Error removing %s consumer %s\n", kind, obj.GetName())
			return
		}
		if err := pollDeleted(ctx, c, client.ObjectKeyFromObject(obj), obj); err != nil {
			fmt.Printf("!! Error removing %s consumer %s\n", kind, obj.GetName())
		}
	}
	for i := range state.MariaDBConsumers.Items {
		remove("mariadb", &state.MariaDBConsumers.Items[i])
	}
	for i := range state.MongoDBConsumers.Items {
		remove("mongodb", &state.MongoDBConsumers.Items[i])
	}
	for i := range state.PostgreSQLConsumers.Items {
		remove("postgres", &state.PostgreSQLConsumers.Items[i])
	}
}
