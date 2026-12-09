package cli

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/GoEnterpricePlatform/goEP-core/internal/modules"
)

type localModule struct {
	manifest modules.Manifest
	dir      string
	data     []byte
}

// ManageModule activates or deactivates a module, then regenerates all registries.
// With no arguments it lists modules and toggles the selected module.
func ManageModule(args []string) error {
	if len(args) == 0 {
		root, err := findRepositoryRoot()
		if err != nil {
			return fmt.Errorf("find repository root: %w", err)
		}
		addonsDir := filepath.Join(root, "addons")
		all, err := readLocalModules(addonsDir)
		if err != nil {
			return err
		}
		selected, err := selectLocalModule(all, "Select a module to toggle")
		if err != nil {
			return err
		}
		return setModuleActive(root, selected, !all[selected].manifest.IsActive())
	}
	if len(args) != 2 {
		return fmt.Errorf("usage: go run ./cmd/goep module <activate|deactivate> <module-name>")
	}
	var active bool
	switch args[0] {
	case "activate":
		active = true
	case "deactivate":
		active = false
	default:
		return fmt.Errorf("unknown module action %q: choose activate or deactivate", args[0])
	}
	root, err := findRepositoryRoot()
	if err != nil {
		return fmt.Errorf("find repository root: %w", err)
	}
	return setModuleActive(root, args[1], active)
}

// DeleteModule removes a module's source directory and regenerates all registries.
// Interactive use requires typing the module name; direct use requires --yes.
func DeleteModule(args []string) error {
	yes := false
	if len(args) > 0 && args[0] == "--yes" {
		yes = true
		args = args[1:]
	}
	if len(args) > 1 {
		return fmt.Errorf("usage: go run ./cmd/goep module delete [--yes] [module-name]")
	}
	root, err := findRepositoryRoot()
	if err != nil {
		return fmt.Errorf("find repository root: %w", err)
	}
	all, err := readLocalModules(filepath.Join(root, "addons"))
	if err != nil {
		return err
	}
	name := ""
	if len(args) == 1 {
		name = args[0]
	} else {
		name, err = selectLocalModule(all, "Select a module to delete")
		if err != nil {
			return err
		}
	}
	module, exists := all[name]
	if !exists {
		return fmt.Errorf("module %q was not found under addons/", name)
	}
	if err := ensureNoDependents(all, name); err != nil {
		return err
	}
	if !yes {
		fmt.Printf("This removes %s and its source files. Database tables and data are not removed.\nType %q to confirm: ", filepath.ToSlash(filepath.Join("addons", filepath.Base(module.dir))), name)
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && len(line) == 0 {
			return fmt.Errorf("read delete confirmation: %w", err)
		}
		if strings.TrimSpace(line) != name {
			return fmt.Errorf("module deletion cancelled")
		}
	}
	return removeModuleAndRegenerate(root, module)
}

func readLocalModules(addonsDir string) (map[string]localModule, error) {
	entries, err := os.ReadDir(addonsDir)
	if err != nil {
		return nil, fmt.Errorf("read addons directory: %w", err)
	}
	result := make(map[string]localModule, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dir := filepath.Join(addonsDir, entry.Name())
		path := filepath.Join(dir, "manifest.json")
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read module manifest %q: %w", path, err)
		}
		manifest, err := modules.ParseManifest(data)
		if err != nil {
			return nil, fmt.Errorf("parse module manifest %q: %w", path, err)
		}
		if _, exists := result[manifest.Name]; exists {
			return nil, fmt.Errorf("duplicate module name %q", manifest.Name)
		}
		result[manifest.Name] = localModule{manifest: manifest, dir: dir, data: data}
	}
	return result, nil
}

func selectLocalModule(all map[string]localModule, prompt string) (string, error) {
	if len(all) == 0 {
		return "", fmt.Errorf("no modules were found under addons/")
	}
	names := make([]string, 0, len(all))
	for name := range all {
		names = append(names, name)
	}
	sort.Strings(names)
	fmt.Println(prompt)
	for i, name := range names {
		state := "inactive"
		if all[name].manifest.IsActive() {
			state = "active"
		}
		fmt.Printf("  %d) %s [%s]\n", i+1, name, state)
	}
	fmt.Print("Select a module: ")
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && len(line) == 0 {
		return "", fmt.Errorf("read module selection: %w", err)
	}
	selection := strings.TrimSpace(line)
	for i, name := range names {
		if selection == fmt.Sprint(i+1) || selection == name {
			return name, nil
		}
	}
	return "", fmt.Errorf("unknown module selection %q", selection)
}

func setModuleActive(root, name string, active bool) error {
	addonsDir := filepath.Join(root, "addons")
	all, err := readLocalModules(addonsDir)
	if err != nil {
		return err
	}
	module, exists := all[name]
	if !exists {
		return fmt.Errorf("module %q was not found under addons/", name)
	}
	if module.manifest.IsActive() == active {
		state := "inactive"
		if active {
			state = "active"
		}
		fmt.Printf("Module %q is already %s.\n", name, state)
		return nil
	}
	if active {
		for _, dependency := range module.manifest.Depends {
			dep, exists := all[dependency]
			if !exists {
				return fmt.Errorf("cannot activate module %q: dependency %q was not found", name, dependency)
			}
			if !dep.manifest.IsActive() {
				return fmt.Errorf("cannot activate module %q: activate dependency %q first", name, dependency)
			}
		}
	} else if err := ensureNoActiveDependents(all, name); err != nil {
		return err
	}

	var document map[string]json.RawMessage
	if err := json.Unmarshal(module.data, &document); err != nil {
		return fmt.Errorf("decode module manifest %q: %w", name, err)
	}
	activeJSON, _ := json.Marshal(active)
	document["active"] = activeJSON
	updated, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		return fmt.Errorf("encode module manifest %q: %w", name, err)
	}
	updated = append(updated, '\n')
	manifestPath := filepath.Join(module.dir, "manifest.json")
	if err := os.WriteFile(manifestPath, updated, 0o644); err != nil {
		return fmt.Errorf("update module manifest %q: %w", name, err)
	}
	if err := generateModuleRegistries(root); err != nil {
		if restoreErr := os.WriteFile(manifestPath, module.data, 0o644); restoreErr != nil {
			return fmt.Errorf("registry generation failed (%v) and manifest restore failed: %w", err, restoreErr)
		}
		if regenerateErr := generateModuleRegistries(root); regenerateErr != nil {
			return fmt.Errorf("registry generation failed (%v); manifest was restored but registries could not be regenerated: %w", err, regenerateErr)
		}
		return fmt.Errorf("module state and registries were restored because generation failed: %w", err)
	}
	state := "inactive"
	if active {
		state = "active"
	}
	fmt.Printf("Module %q is now %s; registries were regenerated.\n", name, state)
	return nil
}

func ensureNoActiveDependents(all map[string]localModule, name string) error {
	for dependentName, dependent := range all {
		if dependentName == name || !dependent.manifest.IsActive() {
			continue
		}
		for _, dependency := range dependent.manifest.Depends {
			if dependency == name {
				return fmt.Errorf("cannot deactivate module %q: active module %q depends on it", name, dependentName)
			}
		}
	}
	return nil
}

func ensureNoDependents(all map[string]localModule, name string) error {
	for dependentName, dependent := range all {
		if dependentName == name {
			continue
		}
		for _, dependency := range dependent.manifest.Depends {
			if dependency == name {
				return fmt.Errorf("cannot delete module %q: module %q depends on it", name, dependentName)
			}
		}
	}
	return nil
}

func removeModuleAndRegenerate(root string, module localModule) error {
	quarantineDir, err := os.MkdirTemp(root, ".goep-delete-module-")
	if err != nil {
		return fmt.Errorf("prepare module deletion: %w", err)
	}
	removeQuarantineOnExit := true
	defer func() {
		if removeQuarantineOnExit {
			_ = os.RemoveAll(quarantineDir)
		}
	}()
	quarantinedPath := filepath.Join(quarantineDir, filepath.Base(module.dir))
	if err := os.Rename(module.dir, quarantinedPath); err != nil {
		return fmt.Errorf("move module to temporary deletion area: %w", err)
	}
	if err := generateModuleRegistries(root); err != nil {
		if restoreErr := os.Rename(quarantinedPath, module.dir); restoreErr != nil {
			removeQuarantineOnExit = false
			return fmt.Errorf("registry generation failed (%v); module could not be restored and remains at %q: %w", err, quarantinedPath, restoreErr)
		}
		if regenerateErr := generateModuleRegistries(root); regenerateErr != nil {
			return fmt.Errorf("module files were restored, but registries could not be regenerated after the failed delete (%v): %w", err, regenerateErr)
		}
		return fmt.Errorf("module deletion was rolled back because registry generation failed: %w", err)
	}
	if err := os.RemoveAll(quarantineDir); err != nil {
		removeQuarantineOnExit = false
		return fmt.Errorf("registries were regenerated but could not finish deleting module files under %q: %w", quarantineDir, err)
	}
	fmt.Printf("Deleted module %q and regenerated registries. Its database tables and data were left untouched.\n", module.manifest.Name)
	return nil
}
