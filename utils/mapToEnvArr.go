package utils

import (
	"fmt"
)

// converts map of ENV_VAR_NAME: ANY_TYPE_VALUE to passable array into docker env config as arg
func MapToEnvArr(envMap map[string]any) []string {
	var envArr []string
	var envVar string
	for k, v := range envMap {
		envVar = fmt.Sprintf("%s=%s", k, fmt.Sprint(v))
		envArr = append(envArr, envVar)
	}
	return envArr
}