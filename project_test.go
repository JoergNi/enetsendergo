package main

import (
	"reflect"
	"testing"
)

// Shape and content from our Mobilegate (enet_tcp_api.md §3.6), shortened; preceded by an
// indication to prove the parser picks the right object.
const projectListFixture = `{"CMD":"ITEM_UPDATE_IND","NUMBER":18,"STATE":"OFF","VALUE":"0","PROTOCOL":"0.03"}` + "\r\n" +
	`{"CMD":"PROJECT_LIST_RES","PROTOCOL":"0.03","TIMESTAMP":"08154711","PROJECT_ID":"186","FIRMWARE":"0.91",` +
	`"LISTS":[` +
	`{"NUMBER":0,"NAME":"Wohnzimmer","ICON":259,"ITEMS_ORDER":[16,21,28,20,27,19],"VISIBLE":true},` +
	`{"NUMBER":1,"NAME":"Büro","ICON":35,"ITEMS_ORDER":[17,18],"VISIBLE":true},` +
	`{"NUMBER":4,"NAME":"Küche","ICON":3,"ITEMS_ORDER":[23],"VISIBLE":true},` +
	`{"NUMBER":5,"NAME":"Schlafzimmer","ICON":2,"ITEMS_ORDER":[22],"VISIBLE":true},` +
	`{"NUMBER":6,"NAME":"Gästezimmer","ICON":34,"ITEMS_ORDER":[24],"VISIBLE":true},` +
	`{"NUMBER":7,"NAME":"Paul","ICON":34,"ITEMS_ORDER":[25],"VISIBLE":true},` +
	`{"NUMBER":8,"NAME":"Zentral","ICON":257,"ITEMS_ORDER":[0,26],"VISIBLE":true},` +
	`{"NUMBER":9,"NAME":"Raum 9","ICON":1,"ITEMS_ORDER":[29],"VISIBLE":false}],` +
	`"ITEMS":[` +
	`{"NUMBER":0,"NAME":"Zentral ab","TYPE":"Scene","DIMMABLE":false,"WRITEABLE":false,"READABLE":false},` +
	`{"NUMBER":16,"NAME":"Schrank","TYPE":"Binaer","DIMMABLE":false,"WRITEABLE":false,"READABLE":false},` +
	`{"NUMBER":17,"NAME":"Rollo Straße","TYPE":"Jalousie","DIMMABLE":false,"WRITEABLE":false,"READABLE":false},` +
	`{"NUMBER":18,"NAME":"Rollo Garage","TYPE":"Jalousie","DIMMABLE":false,"WRITEABLE":false,"READABLE":false},` +
	`{"NUMBER":19,"NAME":"Essen","TYPE":"Jalousie","DIMMABLE":false,"WRITEABLE":false,"READABLE":false},` +
	`{"NUMBER":20,"NAME":"Schiebetüre","TYPE":"Jalousie","DIMMABLE":false,"WRITEABLE":false,"READABLE":false},` +
	`{"NUMBER":21,"NAME":"Essen Straße","TYPE":"Jalousie","DIMMABLE":false,"WRITEABLE":false,"READABLE":false},` +
	`{"NUMBER":22,"NAME":"Garage","TYPE":"Jalousie","DIMMABLE":false,"WRITEABLE":false,"READABLE":false},` +
	`{"NUMBER":23,"NAME":"Küche","TYPE":"Jalousie","DIMMABLE":false,"WRITEABLE":false,"READABLE":false},` +
	`{"NUMBER":24,"NAME":"Jalousie Gäste","TYPE":"Jalousie","DIMMABLE":false,"WRITEABLE":false,"READABLE":false},` +
	`{"NUMBER":25,"NAME":"Jalousie Leer","TYPE":"Jalousie","DIMMABLE":false,"WRITEABLE":false,"READABLE":false},` +
	`{"NUMBER":26,"NAME":"EG Zentral","TYPE":"Jalousie","DIMMABLE":false,"WRITEABLE":false,"READABLE":false},` +
	`{"NUMBER":27,"NAME":"Spots Essen","TYPE":"Dimmer","DIMMABLE":false,"WRITEABLE":false,"READABLE":false},` +
	`{"NUMBER":28,"NAME":"Spots Wohnen","TYPE":"Dimmer","DIMMABLE":false,"WRITEABLE":false,"READABLE":false},` +
	`{"NUMBER":29,"NAME":"Kanal 29","TYPE":"NONE","DIMMABLE":false,"WRITEABLE":false,"READABLE":false},` +
	`{"NUMBER":41,"NAME":"Alles Aus","TYPE":"Scene","PROGRAMMABLE":"false"},` +
	`{"NUMBER":42,"NAME":"MasterDimmen","TYPE":"Binaer","PROGRAMMABLE":"false"}]}` + "\r\n\r\n"

func TestProjectListRequest_IsReadOnlyGetCommand(t *testing.T) {
	assertContains(t, NewProjectListRequest(), `"CMD":"PROJECT_LIST_GET"`)
}

func TestParseProjectList_SkipsLeadingIndication(t *testing.T) {
	pl, err := ParseProjectList(projectListFixture)
	if err != nil {
		t.Fatal(err)
	}
	if pl.ProjectID != "186" || pl.Firmware != "0.91" {
		t.Errorf("id/firmware = %q/%q", pl.ProjectID, pl.Firmware)
	}
	if len(pl.Items) != 17 || len(pl.Rooms) != 8 {
		t.Errorf("items=%d rooms=%d", len(pl.Items), len(pl.Rooms))
	}
}

func TestParseProjectList_NoResponse_ReturnsError(t *testing.T) {
	if _, err := ParseProjectList(""); err == nil {
		t.Error("expected error for empty response")
	}
}

func TestRoomOf_UsesVisibleRoomsOnly(t *testing.T) {
	pl, _ := ParseProjectList(projectListFixture)
	if got := pl.RoomOf(27); got != "Wohnzimmer" {
		t.Errorf("RoomOf(27) = %q", got)
	}
	if got := pl.RoomOf(29); got != "" {
		t.Errorf("RoomOf(29) = %q, want empty (room hidden)", got)
	}
}

func TestCheckRegistry_RealGate_OnlyReportsUnregisteredChannels(t *testing.T) {
	InitRegistry(NewFakeMobilegate())
	pl, _ := ParseProjectList(projectListFixture)
	got := CheckRegistry(pl, Registry.All)
	want := []string{
		`ch26 "EG Zentral" (Jalousie): on gate, not in registry`,
		`ch42 "MasterDimmen" (Binaer): on gate, not in registry`,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q\nwant %q", got, want)
	}
}

func TestCheckRegistry_ReportsTypeMismatchAndMissingChannel(t *testing.T) {
	pl := &ProjectList{Items: []ProjectItem{{Number: 27, Name: "Spots Essen", Type: "Jalousie"}}}
	things := []*Thing{
		{Name: "LichtEsszimmer", Channel: 27, Type: ThingTypeDimmer},
		{Name: "Ghost", Channel: 30, Type: ThingTypeBlind},
	}
	got := CheckRegistry(pl, things)
	want := []string{
		`ch27 LichtEsszimmer: registry dimmer, gate TYPE "Jalousie" ("Spots Essen")`,
		`ch30 Ghost: not configured on gate`,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q\nwant %q", got, want)
	}
}
