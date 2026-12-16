// Package abi is the root of the helpers for kiln plugins. A plugin is a
// protoc-gen-NAME program; the packages below this one read what kiln or
// protoc sends it and help it write its output. Package plugin is where a
// plugin starts; docs/plugins.md in the kiln repository describes the
// contract. This module is under the
// Apache License 2.0 and never imports the rest of kiln, so a plugin that
// uses it is not bound by kiln's AGPL.
package abi
