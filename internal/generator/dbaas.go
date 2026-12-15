package generator

import (
	"fmt"
	"strings"
)

// getDBaasEnvironment will check the dbaas provider to see if an environment exists or not
func getDBaasEnvironment(
	buildValues *BuildValues,
	dbaasEnvironment *string,
	lagoonOverrideName,
	lagoonType string,
) (bool, error) {
	if buildValues.DBaaSEnvironmentTypeOverrides != nil {
		dbaasEnvironmentTypeSplit := strings.Split(buildValues.DBaaSEnvironmentTypeOverrides.Value, ",")
		for _, sType := range dbaasEnvironmentTypeSplit {
			sTypeSplit := strings.Split(sType, ":")
			if sTypeSplit[0] == lagoonOverrideName {
				*dbaasEnvironment = sTypeSplit[1]
			}
		}
	}
	exists, err := buildValues.DBaaSClient.CheckProvider(buildValues.DBaaSOperatorEndpoint, lagoonType, *dbaasEnvironment)
	if err != nil {
		return exists, fmt.Errorf("there was an error checking DBaaS endpoint %s: %v", buildValues.DBaaSOperatorEndpoint, err)
	}
	return exists, nil
}

// checkExistingDBaaSConsumers checks the provided DBaaSConsumers to see if they match the provided service name and type
// this indicates a consumer has already been provisioned
func checkExistingDBaaSConsumers(lagoonType, lagoonOverrideName string, consumers DBaaSConsumers) bool {
	switch lagoonType {
	case "mariadb", "mariadb-dbaas":
		for _, cons := range consumers.MariaDB {
			if lagoonOverrideName == cons.Name {
				// a consumer exists, so we want to migrate it to a `DatabaseRequest` kind now
				return true
			}
		}
	case "postgres", "postgres-dbaas":
		for _, cons := range consumers.PostgreSQL {
			if lagoonOverrideName == cons.Name {
				// a consumer exists, so we want to migrate it to a `DatabaseRequest` kind now
				return true
			}
		}
	case "mongodb", "mongodb-dbaas":
		for _, cons := range consumers.MongoDB {
			if lagoonOverrideName == cons.Name {
				// a consumer exists, so we want to migrate it to a `DatabaseRequest` kind now
				return true
			}
		}
	}
	return false
}
