package cli

// Windows permissions can't be judged up front, so let the write decide.
func canReplace(string) bool { return true }
