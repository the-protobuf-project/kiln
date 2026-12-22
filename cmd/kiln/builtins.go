package main

import "github.com/spf13/cobra"

// builtinCommentsFlag is the flag that gives built-in files their comments.
const builtinCommentsFlag = "builtin-comments"

// addBuiltinComments adds --builtin-comments to cmd, which sets *on.
func addBuiltinComments(cmd *cobra.Command, on *bool) {
	cmd.Flags().BoolVar(on, builtinCommentsFlag, false, "give the files built into kiln, such as google/api/http.proto, the comments of their text\n(default: kiln.yaml's builtins: comments, else off)")
}

// builtinComments returns what --builtin-comments says, or nil when the flag
// was not given, so that kiln.yaml decides. The flag wins over the file.
func builtinComments(cmd *cobra.Command, on bool) *bool {
	if !cmd.Flags().Changed(builtinCommentsFlag) {
		return nil
	}
	return &on
}
