package templating

import (
	"fmt"

	dbaasv1alpha1 "github.com/uselagoon/dbaas-controller/api/v1alpha1"

	"github.com/uselagoon/build-deploy-tool/internal/generator"
	"github.com/uselagoon/build-deploy-tool/internal/helpers"
	"sigs.k8s.io/yaml"

	corev1 "k8s.io/api/core/v1"
	apivalidation "k8s.io/apimachinery/pkg/api/validation"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	metavalidation "k8s.io/apimachinery/pkg/apis/meta/v1/validation"
)

// GenerateDBaaSV2Template generates the lagoon template to apply.
func GenerateDBaaSV2Template(
	lValues generator.BuildValues,
) (*[]dbaasv1alpha1.DatabaseRequest, error) {
	// separator := []byte("---\n")
	// var result []byte
	var dbaasV2Templates []dbaasv1alpha1.DatabaseRequest

	// add the default labels
	labels := map[string]string{
		"app.kubernetes.io/managed-by": "build-deploy-tool",
		"lagoon.sh/project":            lValues.Project,
		"lagoon.sh/environment":        lValues.Environment,
		"lagoon.sh/environmentType":    lValues.EnvironmentType,
		"lagoon.sh/buildType":          lValues.BuildType,
	}

	// add the default annotations
	annotations := map[string]string{
		"lagoon.sh/version": lValues.LagoonVersion,
	}

	// add any additional labels
	additionalLabels := map[string]string{}
	additionalAnnotations := map[string]string{}
	if lValues.BuildType == "branch" {
		additionalAnnotations["lagoon.sh/branch"] = lValues.Branch
	} else if lValues.BuildType == "pullrequest" {
		additionalAnnotations["lagoon.sh/prNumber"] = lValues.PRNumber
		additionalAnnotations["lagoon.sh/prHeadBranch"] = lValues.PRHeadBranch
		additionalAnnotations["lagoon.sh/prBaseBranch"] = lValues.PRBaseBranch

	}

	for _, serviceValues := range lValues.Services {
		if helpers.Contains(dbaasTypes, serviceValues.Type) {
			additionalLabels["app.kubernetes.io/name"] = serviceValues.Type
			additionalLabels["app.kubernetes.io/instance"] = serviceValues.Name
			additionalLabels["lagoon.sh/template"] = fmt.Sprintf("%sv2-%s", serviceValues.Type, "0.1.0")
			additionalLabels["lagoon.sh/service"] = serviceValues.Name
			additionalLabels["lagoon.sh/service-type"] = serviceValues.Type
			databaseRequest := dbaasv1alpha1.DatabaseRequest{
				TypeMeta: metav1.TypeMeta{
					Kind:       "DatabaseRequest",
					APIVersion: dbaasv1alpha1.GroupVersion.String(),
				},
				ObjectMeta: metav1.ObjectMeta{
					Name: serviceValues.Name,
				},
				Spec: dbaasv1alpha1.DatabaseRequestSpec{
					Selector: serviceValues.DBaaSEnvironment,
					Name:     serviceValues.Name,
				},
			}
			switch serviceValues.Type {
			case "mariadb-dbaas":
				databaseRequest.Spec.Type = "mysql"
			case "mongodb-dbaas":
				databaseRequest.Spec.Type = "mongodb"
			case "postgres-dbaas":
				databaseRequest.Spec.Type = "postgres"
			}
			if serviceValues.HasDBaaSV2Seed {
				databaseRequest.Spec.Seed = &corev1.SecretReference{
					Name:      fmt.Sprintf("%s-seed", serviceValues.Name),
					Namespace: lValues.Namespace,
				}
			}
			databaseRequest.ObjectMeta.Labels = map[string]string{}
			databaseRequest.ObjectMeta.Annotations = map[string]string{}
			for key, value := range labels {
				databaseRequest.ObjectMeta.Labels[key] = value
			}
			for key, value := range annotations {
				databaseRequest.ObjectMeta.Annotations[key] = value
			}
			for key, value := range additionalLabels {
				databaseRequest.ObjectMeta.Labels[key] = value
			}
			for key, value := range additionalAnnotations {
				databaseRequest.ObjectMeta.Annotations[key] = value
			}
			// validate any annotations
			if err := apivalidation.ValidateAnnotations(databaseRequest.ObjectMeta.Annotations, nil); err != nil {
				if len(err) != 0 {
					return nil, fmt.Errorf("the annotations for %s are not valid: %v", serviceValues.Name, err)
				}
			}
			// validate any labels
			if err := metavalidation.ValidateLabels(databaseRequest.ObjectMeta.Labels, nil); err != nil {
				if len(err) != 0 {
					return nil, fmt.Errorf("the labels for %s are not valid: %v", serviceValues.Name, err)
				}
			}

			// check length of labels
			err := helpers.CheckLabelLength(databaseRequest.ObjectMeta.Labels)
			if err != nil {
				return nil, err
			}
			dbaasV2Templates = append(dbaasV2Templates, databaseRequest)
		}
	}
	return &dbaasV2Templates, nil
}

// GenerateDBaaSV2SeedSecret generates the lagoon template to apply.
func GenerateDBaaSV2SeedSecret(
	name, database, password, username, hostname, port string,
	buildValues generator.BuildValues,
) (corev1.Secret, error) {

	// add the default labels
	labels := map[string]string{
		"app.kubernetes.io/managed-by": "build-deploy-tool",
		"app.kubernetes.io/instance":   name,
		"app.kubernetes.io/name":       name,
		"lagoon.sh/template":           "database-seed-0.1.0",
		"lagoon.sh/project":            buildValues.Project,
		"lagoon.sh/environment":        buildValues.Environment,
		"lagoon.sh/environmentType":    buildValues.EnvironmentType,
		"lagoon.sh/buildType":          buildValues.BuildType,
	}

	// add the default annotations
	annotations := map[string]string{}

	// add any additional labels
	if buildValues.BuildType == "branch" {
		annotations["lagoon.sh/branch"] = buildValues.Branch
	} else if buildValues.BuildType == "pullrequest" {
		annotations["lagoon.sh/prNumber"] = buildValues.PRNumber
		annotations["lagoon.sh/prHeadBranch"] = buildValues.PRHeadBranch
		annotations["lagoon.sh/prBaseBranch"] = buildValues.PRBaseBranch
	}

	seedSecret := corev1.Secret{
		TypeMeta: metav1.TypeMeta{
			Kind:       "Secret",
			APIVersion: corev1.SchemeGroupVersion.Version,
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:        name,
			Labels:      labels,
			Annotations: annotations,
		},
	}
	seedSecret.StringData = map[string]string{
		"database": database,
		"password": password,
		"username": username,
		"hostname": hostname,
		"port":     port,
	}

	return seedSecret, nil
}

func TemplateDBaaSRequest(dbaas *dbaasv1alpha1.DatabaseRequest) ([]byte, error) {
	separator := []byte("---\n")
	var templateYAML []byte
	dbBytes, err := yaml.Marshal(dbaas)
	if err != nil {
		return nil, fmt.Errorf("couldn't generate template: %v", err)
	}
	restoreResult := append(separator[:], dbBytes[:]...)
	templateYAML = append(templateYAML, restoreResult[:]...)
	return templateYAML, nil
}
