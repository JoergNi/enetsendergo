package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Test-only tool (not in the add-on binary): parses the Mobilegate's PROJECT_LIST_RES — rooms and all
// channels with installer-assigned names and types — and cross-checks it with the hard-coded registry.
// Live check: go test -run TestIntegration_ProjectList -v .
// The registry stays hard-coded (HA entity names derive from it, and the gate names were swapped
// during commissioning before, see "Gate name corrections" in enet_tcp_api.md).
type ProjectList struct {
	ProjectID string        `json:"PROJECT_ID"`
	Firmware  string        `json:"FIRMWARE"`
	Rooms     []ProjectRoom `json:"LISTS"`
	Items     []ProjectItem `json:"ITEMS"`
}

type ProjectRoom struct {
	Number     int    `json:"NUMBER"`
	Name       string `json:"NAME"`
	ItemsOrder []int  `json:"ITEMS_ORDER"`
	Visible    bool   `json:"VISIBLE"`
}

type ProjectItem struct {
	Number int    `json:"NUMBER"`
	Name   string `json:"NAME"`
	Type   string `json:"TYPE"`
}

func NewProjectListRequest() string {
	msg := EnetCommandMessage{CMD: "PROJECT_LIST_GET", Protocol: "0.03", Timestamp: "1421948265"}
	b, _ := json.Marshal(msg)
	return string(b) + "\r\n\r\n"
}

// ParseProjectList decodes the PROJECT_LIST_RES object from a raw response that may carry other
// messages (indications) before or after it.
func ParseProjectList(response string) (*ProjectList, error) {
	idx := strings.Index(response, `"PROJECT_LIST_RES"`)
	if idx < 0 {
		return nil, errors.New("no PROJECT_LIST_RES in response")
	}
	start := strings.LastIndex(response[:idx], "{")
	if start < 0 {
		return nil, errors.New("malformed PROJECT_LIST_RES")
	}
	var pl ProjectList
	if err := json.NewDecoder(strings.NewReader(response[start:])).Decode(&pl); err != nil {
		return nil, fmt.Errorf("decode PROJECT_LIST_RES: %w", err)
	}
	return &pl, nil
}

// RoomOf returns the name of the visible room that lists the channel, or "".
func (pl *ProjectList) RoomOf(channel int) string {
	for _, r := range pl.Rooms {
		if !r.Visible {
			continue
		}
		for _, c := range r.ItemsOrder {
			if c == channel {
				return r.Name
			}
		}
	}
	return ""
}

// gateTypeFor maps a registry type to the TYPE string the gate uses for it.
var gateTypeFor = map[ThingType]string{
	ThingTypeSwitch: "Binaer",
	ThingTypeBlind:  "Jalousie",
	ThingTypeDimmer: "Dimmer",
}

// CheckRegistry compares the hard-coded registry with the gate's project list and returns one
// line per discrepancy: registry channels missing on the gate or with a different type, and gate
// channels with a real type (not NONE/Scene) that the registry does not know.
func CheckRegistry(pl *ProjectList, things []*Thing) []string {
	byNum := make(map[int]ProjectItem, len(pl.Items))
	for _, it := range pl.Items {
		byNum[it.Number] = it
	}
	known := make(map[int]bool, len(things))
	var out []string
	for _, t := range things {
		known[t.Channel] = true
		it, ok := byNum[t.Channel]
		if !ok || it.Type == "NONE" {
			out = append(out, fmt.Sprintf("ch%d %s: not configured on gate", t.Channel, t.Name))
			continue
		}
		if want := gateTypeFor[t.Type]; it.Type != want {
			out = append(out, fmt.Sprintf("ch%d %s: registry %s, gate TYPE %q (%q)", t.Channel, t.Name, t.Type, it.Type, it.Name))
		}
	}
	var extra []int
	for n, it := range byNum {
		if !known[n] && it.Type != "NONE" && it.Type != "Scene" {
			extra = append(extra, n)
		}
	}
	sort.Ints(extra)
	for _, n := range extra {
		it := byNum[n]
		out = append(out, fmt.Sprintf("ch%d %q (%s): on gate, not in registry", n, it.Name, it.Type))
	}
	return out
}
