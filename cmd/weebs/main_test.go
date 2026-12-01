//go:build !dev

package main

import "testing"

// The deploy build must not contain the local admin account of dev builds.
func TestDeployBuildHasNoDevSetup(t *testing.T) {
	if devSetup != nil {
		t.Fatal("devSetup is set in a build without -tags dev")
	}
}
