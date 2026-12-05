package main

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type jObj struct {
	i any
}

// data
const (
	jsonStr    = `"200 OK!"`
	jsonObj    = `{ "data": { "id": 21, "name": "etz", "age": 24, "tags": ["hey","yes","now"], "properties": [{ "type": "house", "cost": 2340.23 },{ "type": "garage", "cost": 240.10 }] } }`
	jsonIntArr = `[ 1,2,3,5,7,11,13,17,19,23,29,31 ]`
)

// search patterns
const (
	getStr          = ""
	searchInObject  = "data.age"
	searchInObject1 = "data.tags[2]"
	searchInObject2 = "data.properties[0].type"
	searchInObject3 = "data.properties[0].cost"
	searchInObject4 = "data.properties[1]"
	searchInArray1  = "[2]"
	searchInArray2  = "[0]"
	searchInArray3  = "[5]"
)

func main() {
	var v interface{}
	if err := json.Unmarshal([]byte(jsonObj), &v); err != nil {
		fmt.Printf("failed to read response body %v", err)
	}
	fmt.Println("search in object 0: ", searchInObjectBySearchString(searchInObject, v))
	fmt.Println("search in object 1: ", searchInObjectBySearchString(searchInObject1, v))
	fmt.Println("search in object 2: ", searchInObjectBySearchString(searchInObject2, v))
	fmt.Println("search in object 3: ", searchInObjectBySearchString(searchInObject3, v))
	fmt.Println("search in object 4: ", searchInObjectBySearchString(searchInObject4, v))

	if err := json.Unmarshal([]byte(jsonIntArr), &v); err != nil {
		fmt.Printf("failed to read response body %v", err)
	}
	fmt.Println("search in array 1: ", searchInObjectBySearchString(searchInArray1, v))
	fmt.Println("search in array 2: ", searchInObjectBySearchString(searchInArray2, v))
	fmt.Println("search in array 3: ", searchInObjectBySearchString(searchInArray3, v))

	if err := json.Unmarshal([]byte(jsonStr), &v); err != nil {
		fmt.Printf("failed to read response body %v", err)
	}
	fmt.Println("get string: ", searchInObjectBySearchString(getStr, v))
}

func searchInObjectBySearchString(pattern string, obj any) any {
	jObj := jObj{i: obj}
	if pattern == "" {
		jObj.i = findPropertyInObjectByPattern("", jObj.i)
		return jObj.i
	}
	for _, s := range createPatternSearchSequence(pattern) {
		jObj.i = findPropertyInObjectByPattern(s, jObj.i)
	}
	return jObj.i
}

func createPatternSearchSequence(pattern string) []string {
	patterns := []string{}
	for _, s := range strings.Split(pattern, ".") {
		if strings.Contains(s, "[") {
			slice := strings.Split(s, "")
			if !strings.HasPrefix(s, "[") {
				patterns = append(patterns, strings.Join(slice[0:len(s)-3], ""))
				patterns = append(patterns, strings.Join(slice[len(s)-3:len(s)], ""))
			} else {
				patterns = append(patterns, s)
			}
		} else {
			patterns = append(patterns, s)
		}
	}
	return patterns
}

func findPropertyInObjectByPattern(search string, obj any) any {
	switch determineJsonType(obj) {
	case "array":
		splitted := strings.Split(search, "")
		num, _ := strconv.Atoi(splitted[len(search)-2])
		newObj := obj.([]interface{})
		return newObj[num]
	case "object":
		newObj := obj.(map[string]interface{})
		return newObj[search]
	case "string":
		return obj
	}
	return obj
}

func determineJsonType(v interface{}) string {
	switch v.(type) {
	case map[string]interface{}:
		return "object"
	case []interface{}:
		return "array"
	case string:
		return "string"
	case int:
		return "int"
	case float32:
		return "float32"
	default:
		return "value"
	}
}

func determineJsonArrayLength(v interface{}) int {
	if determineJsonType(v) == "array" {
		return len(v.([]interface{}))
	}
	return 0
}
