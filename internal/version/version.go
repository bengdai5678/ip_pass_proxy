// Package version carries the version of the workspace.
//
// The version is a constant of the source tree, so that the workspace can
// report which build is running without reading it from the environment or
// from the database.
package version

// Version is the version of the workspace.
//
// It is shown in the shared core card of the settings page, so that the
// administrator can tell which build a deployment runs.
const Version = "0.1.0"
