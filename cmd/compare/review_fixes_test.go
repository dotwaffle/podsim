package main

import (
	"bytes"
	"context"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/dotwaffle/podsim/internal/project"
	"github.com/dotwaffle/podsim/internal/scenarios"
	"github.com/dotwaffle/podsim/internal/sim"
)

func TestApplyProjectPoliciesInheritanceAndOverride(t *testing.T) {
	t.Parallel()
	source := scenarios.Small()
	source.Redistribution = false
	source.PickupReassignment = false
	source.SharedRidePartyLimit = 3
	source.SharedRideMode = sim.SharedRideDropOffs
	source.SharedRideMaxStops = 2
	source.GeneratedOrderConsent = sim.SharedConsent
	source.OnboardPickups = true
	source.PlatoonLimit = 4

	opts, err := parseOptions([]string{"-project", "p.json"}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	applyProjectPolicies(&opts, source)
	if !slices.Equal(opts.redistributionPolicies, []string{"off"}) {
		t.Fatalf("redistributionPolicies = %v, want [off]", opts.redistributionPolicies)
	}
	if !slices.Equal(opts.pickupReassignment, []string{"off"}) {
		t.Fatalf("pickupReassignment = %v, want [off]", opts.pickupReassignment)
	}
	if opts.sharingConsent != sim.SharedConsent || !slices.Equal(opts.sharingLimits, []int{3}) ||
		!slices.Equal(opts.sharingModes, []sim.SharedRideMode{sim.SharedRideDropOffs}) || opts.sharingMaxStops != 2 {
		t.Fatalf("sharing = %+v", opts)
	}
	if !opts.projectOnboardPickups || opts.onboardPickups != nil {
		t.Fatalf("onboard inheritance: project=%t explicit=%v", opts.projectOnboardPickups, opts.onboardPickups)
	}
	if opts.projectPlatoonLimit != 4 || opts.platoonPolicies != nil {
		t.Fatalf("platoon inheritance: project=%d explicit=%v", opts.projectPlatoonLimit, opts.platoonPolicies)
	}
	if opts.sharingConsentColumn || opts.pickupReassignmentColumn {
		t.Fatal("inheriting project policies must not add optional report columns")
	}

	// Explicit flags must override project settings.
	overridden, err := parseOptions([]string{
		"-project", "p.json",
		"-redistribution-policies", "on",
		"-pickup-reassignment", "on",
		"-sharing-consent", "private",
		"-sharing-limits", "1",
		"-platoon-policies", "off",
	}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	applyProjectPolicies(&overridden, source)
	if !slices.Equal(overridden.redistributionPolicies, []string{"on"}) ||
		!slices.Equal(overridden.pickupReassignment, []string{"on"}) ||
		overridden.sharingConsent != sim.PrivateConsent ||
		!slices.Equal(overridden.sharingLimits, []int{1}) ||
		overridden.projectPlatoonLimit != 0 {
		t.Fatalf("explicit flags were overwritten: %+v", overridden)
	}
}

func TestOutputCannotOverwriteProject(t *testing.T) {
	t.Parallel()
	path := writeProjectFile(t, project.Default())
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := runCLI(cliInput{
		args:   []string{"-project", path, "-output", path, "-duration", "10s", "-request-every", "5s"},
		stdout: &stdout,
		stderr: &stderr,
	})
	if code != 1 || !strings.Contains(stderr.String(), "output must not replace the project file") {
		t.Fatalf("code=%d stderr=%q", code, stderr.String())
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("project file was modified")
	}
}

func TestRunCLICanceledContextStopsPromptly(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var stdout, stderr bytes.Buffer
	code := runCLIWithContext(ctx, cliInput{
		args:   []string{"-duration", "5m", "-request-every", "10s"},
		stdout: &stdout,
		stderr: &stderr,
	})
	if code != 1 || !strings.Contains(stderr.String(), "context canceled") {
		t.Fatalf("code=%d stderr=%q", code, stderr.String())
	}
}

func TestScreenSharedCompactConfig(t *testing.T) {
	t.Parallel()
	opts, err := parseScreenOptions([]string{"-configs", "LF,SC0,SC", "-arrivals", "1m", "-clear", "1m", "-seeds", "1", "-bands", "quiet"}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(opts.configs, []string{screenLondonFull, screenSharedCompactPlain, screenSharedCompact}) {
		t.Fatalf("configs = %v", opts.configs)
	}
	configs, err := screenConfigs([]string{screenSharedCompactPlain, screenSharedCompact}, screenKnownLines(screenHubMean))
	if err != nil {
		t.Fatal(err)
	}
	if configs[0].config.OrderContract != "" || configs[1].config.OrderContract != sim.ExpressOrderContract {
		t.Fatalf("SC0/SC order contracts: %q / %q", configs[0].config.OrderContract, configs[1].config.OrderContract)
	}
	events := map[screenKey][]screenEvent{{"b", 1}: {{Size: 1, Hub: true}}}
	arm := func(name string) screenArm {
		return screenArm{Config: name, Band: "b", Seed: 1, Outcomes: []screenOutcome{{WaitTicks: 10, JourneyTicks: 10}}}
	}
	pairs, result := screenPairs([]screenArm{arm(screenLondonFull), arm(screenSharedCompactPlain), arm(screenSharedCompact)}, events)
	if len(pairs) != 3 || result != screenUnevaluated {
		t.Fatalf("SC pairs=%d result=%q, want 3 unevaluated", len(pairs), result)
	}
}
