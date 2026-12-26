package cli

import (
	"bufio"
	"cmp"
	"fmt"
	"maps"
	"slices"

	"github.com/cc-select/cc-select/internal/app"
	"github.com/cc-select/cc-select/internal/config"
	"github.com/cc-select/cc-select/internal/i18n"
	"github.com/cc-select/cc-select/internal/prefs"
	"github.com/cc-select/cc-select/internal/presets"
	"github.com/cc-select/cc-select/internal/profile"
	"github.com/spf13/cobra"
)

var editFl addFlags

var editCmd = &cobra.Command{
	Use:  "edit <id>",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		a, err := app.New()
		if err != nil {
			return err
		}
		id := args[0]
		old, exists := a.Config.Providers[id]
		if !exists {
			return fmt.Errorf(i18n.T("cli.edit.missing"), id)
		}

		providerMode := old.IsolationMode
		if editFl.mode != "" {
			providerMode, err = normalizeProviderMode(editFl.mode)
			if err != nil {
				return err
			}
		}
		if err := editProvider(cmd, a, old, editFl, providerMode); err != nil {
			return err
		}
		fmt.Fprintln(cmd.OutOrStdout(), i18n.T("cli.edit.updated", id))
		return nil
	},
}

func init() {
	localizeCmd(editCmd, "cli.edit.short", "cli.edit.long")
	rootCmd.AddCommand(editCmd)
	registerProviderFlags(editCmd, &editFl)
	editCmd.Flags().StringArrayVar(&editFl.addFields, "add-field", nil, "")
	editCmd.Flags().StringArrayVar(&editFl.removeFields, "remove-field", nil, "")
	localizeFlag(editCmd, "add-field", "cli.edit.addFieldFlag")
	localizeFlag(editCmd, "remove-field", "cli.edit.removeFieldFlag")
}

// 只有主动更换预设才套用新模板，此时不继承旧目标的凭据。
func editProvider(cmd *cobra.Command, a *app.App, old config.Provider, fl addFlags, mode prefs.Mode) error {
	if fl.preset != "" && fl.preset != cmp.Or(old.PresetID, "custom") {
		fl.name = cmp.Or(fl.name, old.Name)
		fl.fields = append(fl.fields, fl.addFields...)
		fl, err := readProviderInput(bufio.NewReader(cmd.InOrStdin()), cmd.OutOrStdout(), fl, old.ID, fl.preset)
		if err != nil {
			return err
		}
		return upsertProvider(a, old.ID, fl, mode)
	}
	if len(old.Env) == 0 {
		env, err := profile.ReadEnv(old.ID)
		if err != nil {
			return err
		}
		old.Env = env
	}
	fields, err := parseFieldFlags(append(fl.fields, fl.addFields...))
	if err != nil {
		return err
	}
	env := make(map[string]string, len(old.Env))
	maps.Copy(env, old.Env)
	maps.Copy(env, fields)
	fl = prefilledFrom(env, old, fl)
	if fl.baseURL != "" {
		env["ANTHROPIC_BASE_URL"] = fl.baseURL
	}
	if fl.model != "" {
		env["ANTHROPIC_MODEL"] = fl.model
	}
	for _, key := range fl.removeFields {
		delete(env, key)
	}
	if err := editCredentials(old, fl, fields, env); err != nil {
		return err
	}
	return saveProviderEnv(a, old.ID, fl, mode, env)
}

func prefilledFrom(oldEnv map[string]string, old config.Provider, fl addFlags) addFlags {
	fl.name = cmp.Or(fl.name, old.Name)
	fl.baseURL = cmp.Or(fl.baseURL, oldEnv["ANTHROPIC_BASE_URL"])
	fl.model = cmp.Or(fl.model, oldEnv["ANTHROPIC_MODEL"])
	fl.preset = cmp.Or(fl.preset, old.PresetID, "custom")
	fl.apiFormat = cmp.Or(fl.apiFormat, old.APIFormat)
	fl.authField = cmp.Or(fl.authField, old.AuthField)
	return fl
}

// 地址或认证字段变化时，只能使用本次明确提供的凭据。
func editCredentials(old config.Provider, fl addFlags, fields, env map[string]string) error {
	p, _ := presets.ByID(fl.preset)
	previous := cmp.Or(old.AuthField, string(p.AuthField), config.AuthTokenVar)
	if old.Env[previous] == "" && old.Env["ANTHROPIC_API_KEY"] != "" {
		previous = "ANTHROPIC_API_KEY"
	}
	auth := cmp.Or(fl.authField, previous)
	if auth != config.AuthTokenVar && auth != "ANTHROPIC_API_KEY" {
		return fmt.Errorf("unsupported authentication field %q", auth)
	}
	if auth != previous || env["ANTHROPIC_BASE_URL"] != old.Env["ANTHROPIC_BASE_URL"] {
		delete(env, config.AuthTokenVar)
		delete(env, "ANTHROPIC_API_KEY")
		if fields[auth] != "" {
			env[auth] = fields[auth]
		}
	}
	if fl.apiKey != "" && !p.OAuth {
		env[auth] = fl.apiKey
	}
	return validateEditedEnv(old.ID, p, auth, env)
}

func validateEditedEnv(id string, p presets.Preset, auth string, env map[string]string) error {
	p.RequiredVars = slices.Clone(p.RequiredVars)
	for i, name := range p.RequiredVars {
		if name == string(p.AuthField) {
			p.RequiredVars[i] = auth
		}
	}
	if missing := presets.RequiredMissing(p, env); len(missing) > 0 {
		return fmt.Errorf(i18n.T("cli.add.requiredMissing"), id, presets.FormatMissing(missing))
	}
	return nil
}
