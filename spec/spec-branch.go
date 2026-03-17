package spec

import (
	"fmt"
	"strings"
)

type Branch struct {
	Name    string
	Current bool
}

func NewBranchesFromOutput(output string) []Branch {
	branches := []Branch{}
	for line := range strings.SplitSeq(output, "\n") {
		isCurrent := strings.HasPrefix(strings.TrimSpace(line), "* ")
		line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "* "))
		if line != "" {
			branches = append(branches, Branch{Name: line, Current: isCurrent})
		}
	}
	return branches
}

func RenderBranchesToSTDOUT(local []Branch, remote []Branch, localToRemote map[string]string) {
	if len(local) > 0 {
		fmt.Println("local")
		maxLen := 0
		for _, branch := range local {
			if len(branch.Name) > maxLen {
				maxLen = len(branch.Name)
			}
		}

		for _, localBranch := range local {
			sb := strings.Builder{}

			if localBranch.Current {
				sb.WriteString(" ✔ ")
			} else {
				sb.WriteString("   ")
			}

			if remoteBranch, ok := localToRemote[localBranch.Name]; ok {
				sb.WriteString(fmt.Sprintf("%-*s -> %s", maxLen, localBranch.Name, remoteBranch))
			} else {
				sb.WriteString(localBranch.Name)
			}

			fmt.Println(sb.String())
		}
	}

	if len(remote) > 0 {
		fmt.Println("\nremote")
		for _, branch := range remote {
			fmt.Println("   ", branch.Name)
		}
	}
}
