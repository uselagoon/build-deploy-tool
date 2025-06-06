package templating

import (
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/andreyvit/diff"
	"github.com/uselagoon/build-deploy-tool/internal/dbaasclient"
	"github.com/uselagoon/build-deploy-tool/internal/generator"
)

func TestGenerateDBaaSV2Template(t *testing.T) {
	type args struct {
		lValues generator.BuildValues
	}
	tests := []struct {
		name        string
		description string
		args        args
		want        string
		wantErr     bool
	}{
		{
			name:        "standard-mariadb",
			description: "just a standard mariadb dbaas request",
			args: args{
				lValues: generator.BuildValues{
					Project:         "example-project",
					Environment:     "environment-name",
					EnvironmentType: "production",
					Namespace:       "myexample-project-environment-name",
					BuildType:       "branch",
					LagoonVersion:   "v2.x.x",
					Kubernetes:      "generator.local",
					Branch:          "environment-name",
					Services: []generator.ServiceValues{
						{
							Name:             "mariadb",
							OverrideName:     "mariadb",
							Type:             "mariadb-dbaas",
							DBaaSEnvironment: "production",
						},
					},
				},
			},
			want: "test-resources/dbaasv2/result-mariadb-1.yaml",
		},
		{
			name:        "standard-mariadb-with-seed",
			description: "just a standard mariadb dbaas request with a seed secret",
			args: args{
				lValues: generator.BuildValues{
					Project:         "example-project",
					Environment:     "environment-name",
					EnvironmentType: "production",
					Namespace:       "myexample-project-environment-name",
					BuildType:       "branch",
					LagoonVersion:   "v2.x.x",
					Kubernetes:      "generator.local",
					Branch:          "environment-name",
					Services: []generator.ServiceValues{
						{
							Name:             "mariadb",
							OverrideName:     "mariadb",
							Type:             "mariadb-dbaas",
							DBaaSEnvironment: "production",
							HasDBaaSV2Seed:   true,
						},
					},
				},
			},
			want: "test-resources/dbaasv2/result-mariadb-2.yaml",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// add dbaasclient overrides for tests
			tt.args.lValues.DBaaSClient = dbaasclient.NewClient(dbaasclient.Client{
				RetryMax:     5,
				RetryWaitMin: time.Duration(10) * time.Millisecond,
				RetryWaitMax: time.Duration(50) * time.Millisecond,
			})
			got, err := GenerateDBaaSV2Template(tt.args.lValues)
			if (err != nil) != tt.wantErr {
				t.Errorf("GenerateDBaaSV2Template() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			r1, err := os.ReadFile(tt.want)
			if err != nil {
				t.Errorf("couldn't read file %v: %v", tt.want, err)
			}
			for _, db := range *got {
				templateYAML, err := TemplateDBaaSRequest(&db)
				if err != nil {
					t.Errorf("couldn't generate template: %v", err)
				}
				if !reflect.DeepEqual(string(templateYAML), string(r1)) {
					t.Errorf("GenerateDBaaSV2Template() = \n%v", diff.LineDiff(string(r1), string(templateYAML)))
				}
			}
		})
	}
}
