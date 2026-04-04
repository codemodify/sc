package git

func normalizePathArg(path string) string {
	if path == "*" {
		return "."
	}

	return path
}
