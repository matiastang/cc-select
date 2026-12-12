package cli

import (
	"bufio"
	"fmt"
	"maps"

	"github.com/cc-select/cc-select/internal/app"
	"github.com/cc-select/cc-select/internal/config"
	"github.com/cc-select/cc-select/internal/i18n"
	"github.com/cc-select/cc-select/internal/prefs"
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

		// 旧 env：providers.json 真值优先（Mode P 时代 profile 是派生产物），
		// 空（legacy 形态）回退 profile settings.json——与 daemon/GUI 的取值策略一致。
		oldEnv := old.Env
		if len(oldEnv) == 0 {
			oldEnv, _ = profile.ReadEnv(id)
		}

		// flag 未显式覆盖的字段保留旧值；apiKey 留空 = 保持旧 token。
		editedEnv, err := applyFieldEdits(oldEnv, editFl)
		if err != nil {
			return err
		}
		fl := prefilledFrom(editedEnv, old, editFl)
		r := bufio.NewReader(cmd.InOrStdin())
		fl, err = readProviderInput(r, cmd.OutOrStdout(), fl, id, fl.preset)
		if err != nil {
			return err
		}
		if fl.apiKey == "" {
			fl.apiKey = editedEnv[fl.authField]
			if fl.apiKey == "" {
				fl.apiKey = editedEnv["ANTHROPIC_AUTH_TOKEN"]
			}
		}

		// 解析 per-provider 隔离模式：未传 --mode = 保持旧值；default/inherit = 清除覆盖；其余 = 设置。
		var providerMode prefs.Mode
		switch editFl.mode {
		case "":
			providerMode = old.IsolationMode
		case "default", "inherit":
			providerMode = ""
		default:
			pm, err := normalizeProviderMode(editFl.mode)
			if err != nil {
				return err
			}
			providerMode = pm
		}

		if err := upsertProvider(a, id, fl, providerMode); err != nil {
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

// prefilledFrom 用旧 env 真值 + 旧 provider 元信息填充 flag 默认。
// flag 未显式设置（空串）的字段用旧值；apiKey 不回填（留空=保持）。
func prefilledFrom(oldEnv map[string]string, old config.Provider, fl addFlags) addFlags {
	if fl.name == "" {
		fl.name = old.Name
	}
	if fl.baseURL == "" {
		fl.baseURL = oldEnv["ANTHROPIC_BASE_URL"]
	}
	if fl.model == "" {
		fl.model = oldEnv["ANTHROPIC_MODEL"]
	}
	if fl.preset == "" {
		fl.preset = old.PresetID
	}
	if fl.preset == "" {
		fl.preset = "custom"
	}
	if fl.apiFormat == "" {
		fl.apiFormat = old.APIFormat
	}
	if fl.authField == "" {
		fl.authField = old.AuthField
	}
	fl.fields = nil
	for k, v := range oldEnv {
		if k != "ANTHROPIC_BASE_URL" && k != "ANTHROPIC_MODEL" {
			fl.fields = append(fl.fields, k+"="+v)
		}
	}
	return fl
}

// 使用独立副本，先合并显式值，再删除指定字段。专用参数最终由 prefilledFrom 保留。
func applyFieldEdits(oldEnv map[string]string, fl addFlags) (map[string]string, error) {
	fields := make(map[string]string, len(oldEnv))
	maps.Copy(fields, oldEnv)
	for _, flags := range [][]string{fl.fields, fl.addFields} {
		values, err := parseFieldFlags(flags)
		if err != nil {
			return nil, err
		}
		maps.Copy(fields, values)
	}
	for _, k := range fl.removeFields {
		delete(fields, k)
	}
	return fields, nil
}
