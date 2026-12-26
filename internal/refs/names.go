package refs

// ValidBranchName reports whether name can name a branch: English letters,
// digits, '.', '_' and '-', not starting with '-' or '.', and not "HEAD".
// Such a name is always a single, safe path element.
func ValidBranchName(name string) bool {
	if name == "" || name == "HEAD" || name[0] == '-' || name[0] == '.' {
		return false
	}
	for _, c := range []byte(name) {
		switch {
		case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z', '0' <= c && c <= '9':
		case c == '.' || c == '_' || c == '-':
		default:
			return false
		}
	}
	return true
}
