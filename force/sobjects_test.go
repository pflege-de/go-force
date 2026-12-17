package force

import (
	"math/rand/v2"
	"net/http"
	"testing"

	"github.com/pflege-de/go-force/v2/sobjects"
)

const (
	AccountId      = "001i000000RxW18"
	CustomObjectId = "a00i0000009SPer"
)

type CustomSObject struct {
	sobjects.BaseSObject
	Active    bool   `force:"Active__c"`
	AccountId string `force:"Account__c"`
}

func (t *CustomSObject) ApiName() string {
	return "CustomObject__c"
}

func TestDescribeSobjects(t *testing.T) {
	forceApi := createTest()
	objects, err := forceApi.DescribeSObjects()
	if err != nil {
		t.Fatal("Failed to retrieve SObjects", err)
	}
	t.Logf("SObjects for Account Retrieved: %+v", objects)
}

func TestDescribeSObject(t *testing.T) {
	forceApi := createTest()
	acc := &sobjects.Account{}

	desc, err := forceApi.DescribeSObject(acc)
	if err != nil {
		t.Fatalf("Cannot retrieve SObject Description for Account SObject: %v", err)
	}

	t.Logf("SObject Description for Account Retrieved: %+v", desc)
}

func TestDescribeSObject_allFieldsSkipsLocation(t *testing.T) {
	fApi := newTestForceApi(roundTripperFunc(func(*http.Request) (*http.Response, error) {
		return jsonResponse(`{"fields":[{"name":"Geo","type":"location"},{"name":"Id","type":"id"},{"name":"Geo2","type":"location"},{"name":"Name","type":"string"}]}`), nil
	}))
	fApi.apiSObjects = map[string]*SObjectMetaData{"Account": {}}
	fApi.apiSObjectDescriptions = map[string]*SObjectDescription{}

	desc, err := fApi.DescribeSObject(&sobjects.Account{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := "Id, Name"; desc.AllFields != want {
		t.Errorf("AllFields = %q, want %q", desc.AllFields, want)
	}
}

func TestGetSObject(t *testing.T) {
	forceApi := createTest()
	// Test Standard Object
	acc := &sobjects.Account{}

	err := forceApi.GetSObject(AccountId, nil, acc)
	if err != nil {
		t.Fatalf("Cannot retrieve SObject Account: %v", err)
	}

	t.Logf("SObject Account Retrieved: %+v", acc)

	// Test Custom Object
	customObject := &CustomSObject{}

	err = forceApi.GetSObject(CustomObjectId, nil, customObject)
	if err != nil {
		t.Fatalf("Cannot retrieve SObject CustomObject: %v", err)
	}

	t.Logf("SObject CustomObject Retrieved: %+v", customObject)

	// Test Custom Object Field Retrieval
	fields := []string{"Name", "Id"}

	accFields := &sobjects.Account{}

	err = forceApi.GetSObject(AccountId, fields, accFields)
	if err != nil {
		t.Fatalf("Cannot retrieve SObject Account fields: %v", err)
	}

	t.Logf("SObject Account Name and Id Retrieved: %+v", accFields)
}

func TestUpdateSObject(t *testing.T) {
	forceApi := createTest()
	// Need some random text for updating a field.
	someText := randomString(10)

	// Test Standard Object
	acc := &sobjects.Account{}
	acc.Name = someText

	err := forceApi.UpdateSObject(AccountId, acc)
	if err != nil {
		t.Fatalf("Cannot update SObject Account: %v", err)
	}

	// Read back and verify
	err = forceApi.GetSObject(AccountId, nil, acc)
	if err != nil {
		t.Fatalf("Cannot retrieve SObject Account: %v", err)
	}

	if acc.Name != someText {
		t.Fatalf("Update SObject Account failed. Failed to persist.")
	}

	t.Logf("Updated SObject Account: %+v", acc)
}

func TestInsertDeleteSObject(t *testing.T) {
	t.Skip("unavailable due to storage limits exceeded error for the test instance")

	fapi := createTest()
	objectId := insertSObject(fapi, t)
	deleteSObject(fapi, t, objectId)
}

func insertSObject(forceApi ForceApiInterface, t *testing.T) string {
	t.Helper()
	// Need some random text for name field.
	someText := randomString(10)

	// Test Standard Object
	acc := &sobjects.Account{}
	acc.Name = someText

	resp, err := forceApi.InsertSObject(acc)
	if err != nil {
		t.Fatalf("Insert SObject Account failed: %v", err)
	}

	if len(resp.Id) == 0 {
		t.Fatalf("Insert SObject Account failed to return Id: %+v", resp)
	}

	return resp.Id
}

func deleteSObject(fapi ForceApiInterface, t *testing.T, id string) {
	t.Helper()
	// Test Standard Object
	acc := &sobjects.Account{}

	err := fapi.DeleteSObject(id, acc)
	if err != nil {
		t.Fatalf("Delete SObject Account failed: %v", err)
	}

	// Read back and verify
	err = fapi.GetSObject(id, nil, acc)
	if err == nil {
		t.Fatalf("Delete SObject Account failed, was able to retrieve deleted object: %+v", acc)
	}
}

func randomString(l int) string {
	bytes := make([]byte, l)
	for i := range l {
		bytes[i] = byte(randInt(65, 90))
	}
	return string(bytes)
}

func randInt(min int, max int) int {
	return min + rand.IntN(max-min)
}
