package model

import "testing"

func TestSchedulingProjectPreparationPortableClosures(t *testing.T) {
	for _, bundle := range SchedulingProjectPreparationBundles() {
		if len(bundle.Packages) > 50 {
			t.Fatalf("too many packages: %s %d", bundle.Root.PackageID, len(bundle.Packages))
		}
		for _, lock := range bundle.Packages {
			if lock.Package.Kernel != "composite" || lock.Package.Behavior == nil {
				t.Fatalf("nonportable package %s", lock.Package.ID)
			}
			if len(lock.Package.Behavior.Nodes) > 32 {
				t.Fatalf("oversized graph %s: %d", lock.Package.ID, len(lock.Package.Behavior.Nodes))
			}
		}
	}
}
