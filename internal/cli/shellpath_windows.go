package cli

// Setup does not edit profiles on Windows.
func canReplace(string) bool { return false }
