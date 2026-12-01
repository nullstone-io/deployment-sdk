package lambda

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/mitchellh/colorstring"
)

// DefaultVersionsToKeep is how many published versions remain after a deploy when the module does not say.
const DefaultVersionsToKeep = 3

// versionActiveTimeout bounds how long we wait for AWS to prepare a published version.
// With SnapStart, AWS initializes the function and snapshots it before the version becomes usable.
const versionActiveTimeout = 10 * time.Minute

// VersionsToKeep resolves the optional `lambda_versions_to_keep` module output into how many published
// versions to retain after a deploy.
// usingDefault is true when the module did not emit the output.
// The live version is never pruned, so anything below 1 is treated as 1.
func VersionsToKeep(output *int) (keep int, usingDefault bool) {
	if output == nil {
		return DefaultVersionsToKeep, true
	}
	if *output < 1 {
		return 1, false
	}
	return *output, false
}

// PrintRolloutOutputs reports the outputs that drive a version rollout.
// It prints nothing when the module does not emit an alias.
func PrintRolloutOutputs(stderr io.Writer, alias string, versionsToKeep *int) {
	if alias == "" {
		return
	}
	fmt.Fprintf(stderr, "	lambda_alias:   %s\n", alias)
	keep, usingDefault := VersionsToKeep(versionsToKeep)
	if usingDefault {
		fmt.Fprintf(stderr, "	lambda_versions_to_keep: %d (using default)\n", keep)
	} else {
		fmt.Fprintf(stderr, "	lambda_versions_to_keep: %d\n", keep)
	}
}

// RolloutVersion snapshots what was just deployed as a numbered version of the function, waits for AWS to
// prepare it, then moves the alias to it; this is the moment the deploy takes effect.
// The alias cannot move any earlier: AWS rejects pointing an alias at a version that is not ready.
// Older versions are then pruned, keeping the newest `keep`.
func RolloutVersion(ctx context.Context, stderr io.Writer, infra Outputs, alias string, keep int, description string, heartbeat func(activity string) func(elapsed time.Duration)) error {
	colorstring.Fprintln(stderr, "[bold]Publishing lambda version")
	version, err := PublishVersion(ctx, infra, description)
	if err != nil {
		return fmt.Errorf("error publishing lambda version: %w", err)
	}
	fmt.Fprintf(stderr, "	lambda version: %s\n", version)
	if err := WaitForVersionActive(ctx, infra, version, versionActiveTimeout, heartbeat("prepare the published version")); err != nil {
		return fmt.Errorf("error waiting for lambda version %s: %w", version, err)
	}
	colorstring.Fprintln(stderr, "[green]Lambda version published")

	colorstring.Fprintf(stderr, "[bold]Pointing alias %q at lambda version %s\n", alias, version)
	if err := UpdateAlias(ctx, infra, alias, version); err != nil {
		return fmt.Errorf("error updating lambda alias %q: %w", alias, err)
	}
	colorstring.Fprintln(stderr, "[green]Alias updated")

	// The deploy is live at this point; failing to clean up old versions should not fail it.
	deleted, err := PruneVersions(ctx, infra, keep)
	if len(deleted) > 0 {
		fmt.Fprintf(stderr, "	removed %d old lambda version(s)\n", len(deleted))
	}
	if err != nil {
		colorstring.Fprintf(stderr, "[yellow]Could not remove old lambda versions: %s\n", err)
	}
	return nil
}
