package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type asset struct{ source, target string }
type component struct {
	name, hint string
	files      []asset
}
type catalog []component
type setup struct {
	store
	source *os.Root
	items  catalog
}

func (a setup) plan(command string, selection []component, replace bool) ([]change, error) {
	pending, err := read(a.home, a.journal())
	if err != nil {
		return nil, err
	}
	if pending.Exists {
		return nil, errors.New("unfinished transaction, run recover")
	}
	old, err := read(a.home, a.manifest())
	if err != nil {
		return nil, err
	}
	tracked := map[string]record{}
	if old.Exists {
		if err = json.Unmarshal(old.Data, &tracked); err != nil || tracked == nil {
			return nil, errors.New("invalid installer state")
		}
	}
	var changes []change
	seen := map[string]bool{}
	for _, item := range selection {
		for _, asset := range item.files {
			path := filepath.FromSlash(asset.target)
			if seen[path] {
				return nil, fmt.Errorf("duplicate destination %s", path)
			}
			seen[path] = true
			current, err := read(a.home, path)
			if err != nil && command == "status" {
				fmt.Printf("%-14s blocked     %s\n", item.name, err)
				continue
			}
			if err != nil {
				return nil, err
			}
			entry, managed := tracked[path]
			if managed && entry.Component != item.name {
				return nil, fmt.Errorf("owned by %s: %s", entry.Component, path)
			}
			modified := managed && current.digest() != entry.Installed
			if command == "status" {
				status := "available"
				switch {
				case modified:
					status = "modified"
				case managed:
					status = "installed"
				case current.Exists:
					status = "unmanaged"
				}
				fmt.Printf("%-14s %-11s %s\n", item.name, status, path)
				continue
			}
			if modified {
				return nil, fmt.Errorf("preserve local edits before proceeding: %s", path)
			}
			var next file
			action := "install"
			if command == "uninstall" {
				if !managed {
					continue
				}
				next = entry.Original
				delete(tracked, path)
				action = "restore"
				if !next.Exists {
					action = "remove"
				}
			} else {
				if command == "update" && !managed {
					continue
				}
				input, err := read(a.source, filepath.FromSlash(asset.source))
				if err != nil {
					return nil, err
				}
				if !input.Exists {
					return nil, fmt.Errorf("missing source %s", asset.source)
				}
				next = content(input.Data)
				if asset.source == "yasb/config.yaml" {
					script := filepath.Join(a.home.Name(), filepath.Dir(path), "battery-status.ps1")
					if !strings.Contains(string(next.Data), "__MOONSTICE_BATTERY_SCRIPT__") {
						return nil, errors.New("missing YASB battery marker")
					}
					next.Data = []byte(strings.ReplaceAll(string(next.Data), "__MOONSTICE_BATTERY_SCRIPT__", strings.ReplaceAll(script, "'", "''")))
				}
				if current.Exists && current.digest() == next.digest() {
					fmt.Println("unchanged", path)
					continue
				}
				if !managed {
					if current.Exists && !replace {
						return nil, fmt.Errorf("unmanaged file %s, review before using --replace", path)
					}
					entry = record{Component: item.name, Original: current}
					if current.Exists {
						action = "back up and replace"
					}
				} else {
					action = "update"
				}
				entry.Installed = next.digest()
				tracked[path] = entry
			}
			fmt.Printf("%-14s %-20s %s\n", item.name, action, path)
			changes = append(changes, change{path, current, next})
		}
	}
	if len(changes) > 0 {
		data, err := json.Marshal(tracked)
		if err != nil {
			return nil, err
		}
		changes = append(changes, change{a.manifest(), old, content(data)})
	}
	return changes, nil
}
