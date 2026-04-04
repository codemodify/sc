package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

const (
	k_command_icon_version     = "\u2709"
	k_command_icon_config      = "\u2699"
	k_command_icon_config_list = "\u2630"
	k_command_icon_config_set  = "\u270E"

	k_command_icon_repo_init  = "\u21AF"
	k_command_icon_repo_clone = "\u2B07"
	k_command_icon_repo_info  = "\u2709"

	k_command_icon_branch_list   = "\u2630"
	k_command_icon_branch_create = "\u21AF"
	k_command_icon_branch_delete = "\u2622"
	k_command_icon_branch_switch = "\u21B9"
	k_command_icon_branch_merge  = "\u2442"
	k_command_icon_branch_rebase = "\u21B7"
	k_command_icon_branch_pr     = "\u2197"

	k_command_icon_commit_list = "\u2630"
	k_command_icon_commit_pull = "\u2B07"
	k_command_icon_commit_undo = "\u21B6"
	k_command_icon_commit_save = "\u2714"
	k_command_icon_commit_push = "\u2B06"

	k_command_icon_change_list   = "\u2630"
	k_command_icon_change_add    = "\u271A"
	k_command_icon_change_remove = "\u2716"
	k_command_icon_change_reset  = "\u21BB"
	k_command_icon_change_diff   = "\u2260"

	k_command_icon_stash_list   = "\u2630"
	k_command_icon_stash_add    = "\u271A"
	k_command_icon_stash_remove = "\u2716"
	k_command_icon_stash_delete = "\u2622"

	k_command_icon_tag_list   = "\u2630"
	k_command_icon_tag_pull   = "\u2B07"
	k_command_icon_tag_create = "\u21AF"
	k_command_icon_tag_delete = "\u2622"
	k_command_icon_tag_push   = "\u2B06"
)

func InitCommands(backend spec.Backend, version string) *cliflags.Command {
	appRootCmd := &cliflags.Command{
		Name:        filepath.Base(os.Args[0]),
		Description: fmt.Sprintf("Source Control Made Easy @ %s", version),
		Examples: []string{
			"branch list",
			"change list",
		},
	}
	appRootCmd.AddCommand(versionCmd(version))
	appRootCmd.AddCommand(configCmd(backend))
	appRootCmd.AddCommand(repoCmd(backend))
	appRootCmd.AddCommand(branchCmd(backend))
	appRootCmd.AddCommand(commitCmd(backend))
	appRootCmd.AddCommand(changeCmd(backend))
	appRootCmd.AddCommand(stashCmd(backend))
	appRootCmd.AddCommand(tagCmd(backend))

	return appRootCmd
}
