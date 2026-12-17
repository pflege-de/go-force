package sobjects

import (
	"cmp"
	"maps"
	"reflect"
	"strings"
)

var baseFieldNameMap = map[string]string{
	"Id":               "Id",
	"IsDeleted":        "IsDeleted",
	"Name":             "Name",
	"CreatedDate":      "CreatedDate",
	"CreatedById":      "CreatedById",
	"LastModifiedDate": "LastModifiedDate",
	"LastModifiedById": "LastModifiedById",
	"SystemModstamp":   "SystemModstamp",
}

// Base struct that contains fields that all objects, standard and custom, include.
type BaseSObject struct {
	Attributes       SObjectAttributes `force:"attributes,omitempty" json:"-"`
	Id               string            `force:",omitempty" json:",omitempty"`
	IsDeleted        bool              `force:",omitempty" json:",omitempty"`
	Name             string            `force:",omitempty" json:",omitempty"`
	CreatedDate      *Time             `force:",omitempty" json:",omitempty"`
	CreatedById      string            `force:",omitempty" json:",omitempty"`
	LastModifiedDate *Time             `force:",omitempty" json:",omitempty"`
	LastModifiedById string            `force:",omitempty" json:",omitempty"`
	SystemModstamp   string            `force:",omitempty" json:",omitempty"`
}

type SObjectAttributes struct {
	Type string `force:"type,omitempty"`
	Url  string `force:"url,omitempty"`
}

// Implementing this here because most objects don't have an external id and as such this is not needed.
// Feel free to override this function when embedding the BaseSObject in other structs.
func (b BaseSObject) ExternalIdApiName() string {
	return ""
}

// Fields that are returned in every query response. Use this to build custom structs.
//
//	type MyCustomQueryResponse struct {
//		BaseQuery
//		Records []sobjects.Account `json:"records" force:"records"`
//	}
type BaseQuery struct {
	Done           bool    `json:"Done" force:"done"`
	TotalSize      float64 `json:"TotalSize" force:"totalSize"`
	NextRecordsUri string  `json:"NextRecordsUrl" force:"nextRecordsUrl"`
}

// ConvertFieldNames takes in any interface that inplements SObject and a comma separated list of json field names.
// It converts the json field names to the force struct tag stated equivalent.
func ConvertFieldNames(obj any, jsonFields string) string {
	if jsonFields == "" {
		return ""
	}

	mapping := fieldNameMapping(obj)

	var forceFields []string
	for field := range strings.SplitSeq(jsonFields, ",") {
		if forceField, ok := mapping[field]; ok {
			forceFields = append(forceFields, forceField)
		}
	}

	return strings.Join(forceFields, ",")
}

// Helper function used in ConvertFieldNames
func fieldNameMapping(obj any) map[string]string {
	st := reflect.TypeOf(obj)

	jsonToForce := make(map[string]string, st.NumField())

	for sf := range st.Fields() {
		jName, _, _ := strings.Cut(sf.Tag.Get("json"), ",")
		fName, _, _ := strings.Cut(sf.Tag.Get("force"), ",")

		if jName == "-" || fName == "-" {
			continue
		}

		jsonToForce[cmp.Or(jName, sf.Name)] = cmp.Or(fName, sf.Name)
	}

	maps.Copy(jsonToForce, baseFieldNameMap)

	return jsonToForce
}
