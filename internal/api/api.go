/*
Copyright 2025 The Crossplane Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// Package api provides the API type definitions and validation methods for test suite specifications.
package api

import (
	"fmt"
	"maps"
	"strings"
)

// TestSuiteSpec represents the structure of a testsuite YAML file used by xprin.
type TestSuiteSpec struct {
	Common Common     `json:"common,omitzero"` // Common config for all tests
	Tests  []TestCase `json:"tests"`           // List of test cases
}

// Patches represents XR patching configuration.
type Patches struct {
	XRD                       string `json:"xrd,omitempty"`                         // Path to the XR's or Claim's XRD
	ConnectionSecret          *bool  `json:"connection-secret,omitempty"`           // When true, create a connection secret for the XR
	ConnectionSecretName      string `json:"connection-secret-name,omitempty"`      // Name of the connection secret
	ConnectionSecretNamespace string `json:"connection-secret-namespace,omitempty"` // Namespace of the connection secret
}

// Hooks represents the execution hooks configuration.
type Hooks struct {
	PreTest             []Hook `json:"pre-test,omitempty"`              // Hooks that are executed before the testcase
	PostClaimConversion []Hook `json:"post-claim-conversion,omitempty"` // Hooks that are executed after the claim is converted to an XR, for test cases with a claim
	PostTest            []Hook `json:"post-test,omitempty"`             // Hooks that are executed after the testcase
}

// Hook represents a single executable step with optional metadata.
type Hook struct {
	Name string `json:"name,omitempty"` // Descriptive name for the hook
	Run  string `json:"run"`            // Command to run
}

// AssertionXprin represents a single xprin assertion (single-resource or Count).
type AssertionXprin struct {
	Name     string `json:"name"`                                                                                                                                      // Descriptive name for the assertion
	Type     string `json:"type"               jsonschema:"enum=Count,enum=Exists,enum=NotExists,enum=FieldType,enum=FieldExists,enum=FieldNotExists,enum=FieldValue"` // Type of assertion
	Resource string `json:"resource,omitempty"`                                                                                                                        // Resource identifier for resource-based assertions (format: Kind/Name e.g. "Cluster/platform-aws-rds")
	Field    string `json:"field,omitempty"`                                                                                                                           // Field path for field-based assertions (e.g., "metadata.name")
	Operator string `json:"operator,omitempty" jsonschema:"enum===,enum=is"`                                                                                           // Operator for field value assertions (== or is)
	Value    any    `json:"value,omitempty"`                                                                                                                           // Expected value for the assertion
}

// AssertionGoldenFile represents a single golden-file assertion (compare actual output to expected file; used by diff and dyff).
type AssertionGoldenFile struct {
	Name     string `json:"name"`               // Descriptive name for the assertion
	Expected string `json:"expected"`           // Path to golden (expected) file
	Resource string `json:"resource,omitempty"` // Resource identifier for resource-based assertions (format: Kind/Name e.g. "Cluster/platform-aws-rds")
}

// The types of error that the assertions on errors are about: the failure of crossplane render, and of crossplane validate.
const (
	ErrorTypeRender   = "RenderError"
	ErrorTypeValidate = "ValidateError"
)

// AssertionError represents a single assertion on the error of a phase that is expected to fail.
type AssertionError struct {
	Name     string `json:"name"`                                                                // Descriptive name for the assertion
	Type     string `json:"type"               jsonschema:"enum=RenderError,enum=ValidateError"` // Type of error that is expected
	Operator string `json:"operator,omitempty" jsonschema:"enum===,enum=is,enum=contains"`       // How value is compared with the output of the failed phase (used together with value)
	Value    string `json:"value,omitempty"`                                                     // The text that the output is compared with
}

// Assertions represents assertions grouped by execution engine, and the assertions on errors.
type Assertions struct {
	Xprin  []AssertionXprin      `json:"xprin,omitempty"`  // xprin assertions (in-process)
	Diff   []AssertionGoldenFile `json:"diff,omitempty"`   // diff assertions (go-native compare to golden file)
	Dyff   []AssertionGoldenFile `json:"dyff,omitempty"`   // dyff assertions (dyff between expected and actual)
	Errors []AssertionError      `json:"errors,omitempty"` // assertions on the error of a phase that is expected to fail
}

// Options represents what changes how a test case runs: it can skip the whole test case, its render, or validate.
type Options struct {
	Skip         *bool `json:"skip,omitempty"`          // When true, the whole test case is skipped and reported as SKIP.
	SkipRender   *bool `json:"skip-render,omitempty"`   // When true, the render does not run: validate checks the XR that would be rendered against inputs.crds, if it has any
	SkipValidate *bool `json:"skip-validate,omitempty"` // When true, validate does not run, with or without inputs.crds
}

// HasOptions returns true if any option is set.
func (o *Options) HasOptions() bool {
	return o.Skip != nil || o.SkipRender != nil || o.SkipValidate != nil
}

// IsSkip returns true if Skip is explicitly set to true.
func (o *Options) IsSkip() bool {
	return o.Skip != nil && *o.Skip
}

// IsSkipRender returns true if SkipRender is explicitly set to true.
func (o *Options) IsSkipRender() bool {
	return o.SkipRender != nil && *o.SkipRender
}

// IsSkipValidate returns true if SkipValidate is explicitly set to true.
func (o *Options) IsSkipValidate() bool {
	return o.SkipValidate != nil && *o.SkipValidate
}

// Common represents the common configuration for a testsuite file.
type Common struct {
	Inputs     Inputs     `json:"inputs,omitzero"     jsonschema_extras:"x-xprin-required-merged=true"` // Common inputs (composition, Claim/XR, etc.) for all testcases
	Patches    Patches    `json:"patches,omitzero"`                                                     // Common XR patching configuration for all testcases
	Hooks      Hooks      `json:"hooks,omitzero"`                                                       // Common hooks for all testcases
	Assertions Assertions `json:"assertions,omitzero"`                                                  // Common assertions to validate rendered resources for all testcases
	Options    Options    `json:"options,omitzero"`                                                     // Common options for all testcases
}

// TestCase represents a single test case.
type TestCase struct {
	Name       string     `json:"name"`                                                                 // Descriptive name for the testcase
	ID         string     `json:"id,omitempty"`                                                         // Unique identifier for the testcase
	Needs      []string   `json:"needs,omitempty"     jsonschema:"minItems=1"`                          // IDs of the testcases that this one depends on
	Inputs     Inputs     `json:"inputs,omitzero"     jsonschema_extras:"x-xprin-required-merged=true"` // Inputs of a testcase
	Patches    Patches    `json:"patches,omitzero"`                                                     // XR patching configuration
	Hooks      Hooks      `json:"hooks,omitzero"`                                                       // Execution hooks
	Assertions Assertions `json:"assertions,omitzero"`                                                  // Assertions to validate rendered resources
	Options    Options    `json:"options,omitzero"`                                                     // Options of the testcase
}

// Inputs represents the inputs for a test case or common configuration.
type Inputs struct {
	Claim               string            `json:"claim,omitempty"                jsonschema_extras:"x-xprin-required-merged=true,x-xprin-required-one-of=xr"`    // Path to Claim file
	XR                  string            `json:"xr,omitempty"                   jsonschema_extras:"x-xprin-required-merged=true,x-xprin-required-one-of=claim"` // Path to XR file
	Composition         string            `json:"composition,omitempty"          jsonschema_extras:"x-xprin-required-merged=true"`                               // Path to composition file
	Functions           string            `json:"functions,omitempty"            jsonschema_extras:"x-xprin-required-merged=true"`                               // Path to functions file or directory
	CRDs                []string          `json:"crds,omitempty"`                                                                                                // Paths to CRD files
	ContextFiles        map[string]string `json:"context-files,omitempty"`                                                                                       // Map of context keys to file paths
	ContextValues       map[string]string `json:"context-values,omitempty"`                                                                                      // Map of context keys to inline values
	ObservedResources   string            `json:"observed-resources,omitempty"`                                                                                  // Path to observed resources file
	ExtraResources      string            `json:"extra-resources,omitempty"`                                                                                     // Path to extra resources file
	FunctionCredentials string            `json:"function-credentials,omitempty"`                                                                                // Path to function credentials file
}

// HasConnectionSecret returns true if ConnectionSecret is explicitly set to true.
func (p *Patches) HasConnectionSecret() bool {
	return p.ConnectionSecret != nil && *p.ConnectionSecret
}

// HasPatches returns true if any patches are set.
func (p *Patches) HasPatches() bool {
	return p.XRD != "" ||
		p.HasConnectionSecret() ||
		p.ConnectionSecretName != "" ||
		p.ConnectionSecretNamespace != ""
}

// CheckConnectionSecret validates connection secret configuration:
// - ConnectionSecret unset && ConnectionSecretName/Namespace set => error
// - ConnectionSecret true && ConnectionSecretName/Namespace set => enable
// - ConnectionSecret false && ConnectionSecretName/Namespace set => disable (no error).
func (p *Patches) CheckConnectionSecret() error {
	// If name or namespace are provided, check connection-secret state
	if p.ConnectionSecretName != "" || p.ConnectionSecretNamespace != "" {
		if p.ConnectionSecret == nil {
			// ConnectionSecret unset && ConnectionSecretName/Namespace set => error
			return fmt.Errorf("connection-secret must be set to true when using connection-secret-name or connection-secret-namespace")
		}
		// ConnectionSecret true => enable (no error)
		// ConnectionSecret false => disable (no error)
	}

	return nil
}

// HasPreTestHooks returns true if any pre-test hooks are set.
func (h *Hooks) HasPreTestHooks() bool {
	return len(h.PreTest) > 0
}

// HasPostClaimConversionHooks returns true if any post-claim-conversion hooks are set.
func (h *Hooks) HasPostClaimConversionHooks() bool {
	return len(h.PostClaimConversion) > 0
}

// HasPostTestHooks returns true if any post-test hooks are set.
func (h *Hooks) HasPostTestHooks() bool {
	return len(h.PostTest) > 0
}

// HasHooks returns true if any hooks are set.
func (h *Hooks) HasHooks() bool {
	return h.HasPreTestHooks() || h.HasPostClaimConversionHooks() || h.HasPostTestHooks()
}

// HasAssertionsXprin returns true if any xprin assertions are set.
func (a *Assertions) HasAssertionsXprin() bool {
	return len(a.Xprin) > 0
}

// HasAssertionsDiff returns true if any diff assertions are set.
func (a *Assertions) HasAssertionsDiff() bool {
	return len(a.Diff) > 0
}

// HasAssertionsDyff returns true if any dyff assertions are set.
func (a *Assertions) HasAssertionsDyff() bool {
	return len(a.Dyff) > 0
}

// HasAssertionsGoldenFiles returns true if any golden-file assertions are set: the diff and dyff ones, which compare
// with a golden file, and that update-goldens writes.
func (a *Assertions) HasAssertionsGoldenFiles() bool {
	return a.HasAssertionsDiff() || a.HasAssertionsDyff()
}

// HasAssertionsErrors returns true if any assertions on errors are set.
func (a *Assertions) HasAssertionsErrors() bool {
	return len(a.Errors) > 0
}

// ErrorsOfType returns the assertions on the error of the type, in the order they are listed.
func (a *Assertions) ErrorsOfType(errorType string) []AssertionError {
	var found []AssertionError

	for _, assertion := range a.Errors {
		if assertion.Type == errorType {
			found = append(found, assertion)
		}
	}

	return found
}

// HasAssertions returns true if any assertions are set.
func (a *Assertions) HasAssertions() bool {
	return a.HasAssertionsXprin() || a.HasAssertionsDiff() || a.HasAssertionsDyff() || a.HasAssertionsErrors()
}

// PositionOf returns the position in the file of the first test case that has this ID, or -1 if no test
// case has it. A test case without an ID has none, so the empty string is never an ID.
func (ts *TestSuiteSpec) PositionOf(id string) int {
	if id == "" {
		return -1
	}

	for i := range ts.Tests {
		if ts.Tests[i].ID == id {
			return i
		}
	}

	return -1
}

// HasID tells if some test case has this ID.
func (ts *TestSuiteSpec) HasID(id string) bool {
	return ts.PositionOf(id) >= 0
}

// IsValidID tells if an ID is made only of alphanumeric characters, underscores, and hyphens, and is not empty.
func IsValidID(id string) bool {
	if len(id) == 0 {
		return false
	}

	for _, char := range id {
		if (char < 'a' || char > 'z') && (char < 'A' || char > 'Z') && (char < '0' || char > '9') && char != '_' && char != '-' {
			return false
		}
	}

	return true
}

// HasCommonPatches returns true if any common patches are set in the test suite.
func (ts *TestSuiteSpec) HasCommonPatches() bool {
	return ts.Common.Patches.HasPatches()
}

// HasCommonOptions returns true if any common options are set in the test suite.
func (ts *TestSuiteSpec) HasCommonOptions() bool {
	return ts.Common.Options.HasOptions()
}

// HasCommonHooks returns true if any common hooks are set in the test suite.
func (ts *TestSuiteSpec) HasCommonHooks() bool {
	return ts.Common.Hooks.HasHooks()
}

// HasCommonAssertions returns true if any common assertions are set in the test suite.
func (ts *TestSuiteSpec) HasCommonAssertions() bool {
	return ts.Common.Assertions.HasAssertions()
}

// HasCommon returns true if any common inputs are set in the test suite spec.
func (ts *TestSuiteSpec) HasCommon() bool {
	return ts.Common.Inputs.XR != "" ||
		ts.Common.Inputs.Claim != "" ||
		ts.Common.Inputs.Composition != "" ||
		ts.Common.Inputs.Functions != "" ||
		len(ts.Common.Inputs.CRDs) > 0 ||
		len(ts.Common.Inputs.ContextFiles) > 0 ||
		len(ts.Common.Inputs.ContextValues) > 0 ||
		ts.Common.Inputs.ObservedResources != "" ||
		ts.Common.Inputs.ExtraResources != "" ||
		ts.Common.Inputs.FunctionCredentials != "" ||
		ts.HasCommonPatches() ||
		ts.HasCommonHooks() ||
		ts.HasCommonAssertions() ||
		ts.HasCommonOptions()
}

// HasXR returns true if the TestCase has an XR field specified.
func (tc *TestCase) HasXR() bool {
	return tc.Inputs.XR != ""
}

// HasClaim returns true if the TestCase has a Claim field specified.
func (tc *TestCase) HasClaim() bool {
	return tc.Inputs.Claim != ""
}

// HasPatches checks if any patches are set in the test case.
func (tc *TestCase) HasPatches() bool {
	return tc.Patches.HasPatches()
}

// HasPostClaimConversionHooks checks if any post-claim-conversion hooks are set in the test case.
func (tc *TestCase) HasPostClaimConversionHooks() bool {
	return tc.Hooks.HasPostClaimConversionHooks()
}

// HasPreTestHooks checks if any pre-test hooks are set in the test case.
func (tc *TestCase) HasPreTestHooks() bool {
	return tc.Hooks.HasPreTestHooks()
}

// HasPostTestHooks checks if any post-test hooks are set in the test case.
func (tc *TestCase) HasPostTestHooks() bool {
	return tc.Hooks.HasPostTestHooks()
}

// HasHooks checks if any hooks are set in the test case.
func (tc *TestCase) HasHooks() bool {
	return tc.Hooks.HasHooks()
}

// HasAssertionsXprin checks if any xprin assertions are set in the test case.
func (tc *TestCase) HasAssertionsXprin() bool {
	return tc.Assertions.HasAssertionsXprin()
}

// HasAssertionsErrors checks if any assertions on errors are set in the test case.
func (tc *TestCase) HasAssertionsErrors() bool {
	return tc.Assertions.HasAssertionsErrors()
}

// ExpectedFailures are the phases that a test case expects to fail: the ones that it has assertions on the error of.
type ExpectedFailures struct {
	CrossplaneRender   bool
	CrossplaneValidate bool
}

// ExpectedFailures returns the phases that the test case expects to fail. The test case has to be merged with common,
// which can have the assertions.
func (tc *TestCase) ExpectedFailures() ExpectedFailures {
	return ExpectedFailures{
		CrossplaneRender:   len(tc.Assertions.ErrorsOfType(ErrorTypeRender)) > 0,
		CrossplaneValidate: len(tc.Assertions.ErrorsOfType(ErrorTypeValidate)) > 0,
	}
}

// HasAssertionsDiff checks if any diff assertions are set in the test case.
func (tc *TestCase) HasAssertionsDiff() bool {
	return tc.Assertions.HasAssertionsDiff()
}

// HasAssertionsDyff checks if any dyff assertions are set in the test case.
func (tc *TestCase) HasAssertionsDyff() bool {
	return tc.Assertions.HasAssertionsDyff()
}

// HasAssertionsGoldenFiles checks if any golden-file assertions (diff or dyff) are set in the test case.
func (tc *TestCase) HasAssertionsGoldenFiles() bool {
	return tc.Assertions.HasAssertionsGoldenFiles()
}

// HasAssertions returns true if any assertions are defined.
func (tc *TestCase) HasAssertions() bool {
	return tc.Assertions.HasAssertions()
}

// MergeCommon merges common inputs and patches into the test case.
//
//nolint:gocognit // too many ifs, but not that complex
func (tc *TestCase) MergeCommon(common Common) {
	// An option that the test case sets wins, even when it turns off what common turned on
	if tc.Options.Skip == nil {
		tc.Options.Skip = common.Options.Skip
	}

	if tc.Options.SkipRender == nil {
		tc.Options.SkipRender = common.Options.SkipRender
	}

	if tc.Options.SkipValidate == nil {
		tc.Options.SkipValidate = common.Options.SkipValidate
	}

	if tc.Inputs.XR == "" {
		tc.Inputs.XR = common.Inputs.XR
	}

	if tc.Inputs.Claim == "" {
		tc.Inputs.Claim = common.Inputs.Claim
	}

	if tc.Inputs.Composition == "" {
		tc.Inputs.Composition = common.Inputs.Composition
	}

	if tc.Inputs.Functions == "" {
		tc.Inputs.Functions = common.Inputs.Functions
	}

	if len(tc.Inputs.CRDs) == 0 && len(common.Inputs.CRDs) > 0 {
		tc.Inputs.CRDs = make([]string, len(common.Inputs.CRDs))
		copy(tc.Inputs.CRDs, common.Inputs.CRDs)
	}

	if len(tc.Inputs.ContextFiles) == 0 && len(common.Inputs.ContextFiles) > 0 {
		tc.Inputs.ContextFiles = make(map[string]string)
		maps.Copy(tc.Inputs.ContextFiles, common.Inputs.ContextFiles)
	}

	if len(tc.Inputs.ContextValues) == 0 && len(common.Inputs.ContextValues) > 0 {
		tc.Inputs.ContextValues = make(map[string]string)
		maps.Copy(tc.Inputs.ContextValues, common.Inputs.ContextValues)
	}

	if tc.Inputs.ObservedResources == "" {
		tc.Inputs.ObservedResources = common.Inputs.ObservedResources
	}

	if tc.Inputs.ExtraResources == "" {
		tc.Inputs.ExtraResources = common.Inputs.ExtraResources
	}

	if tc.Inputs.FunctionCredentials == "" {
		tc.Inputs.FunctionCredentials = common.Inputs.FunctionCredentials
	}

	// Always merge patches if common has patches
	if common.Patches.HasPatches() {
		if tc.Patches.XRD == "" {
			tc.Patches.XRD = common.Patches.XRD
		}

		if tc.Patches.ConnectionSecret == nil {
			tc.Patches.ConnectionSecret = common.Patches.ConnectionSecret
		}

		if tc.Patches.ConnectionSecretName == "" {
			tc.Patches.ConnectionSecretName = common.Patches.ConnectionSecretName
		}

		if tc.Patches.ConnectionSecretNamespace == "" {
			tc.Patches.ConnectionSecretNamespace = common.Patches.ConnectionSecretNamespace
		}
	}

	// Always merge hooks if common has hooks
	if common.Hooks.HasHooks() {
		if !tc.HasPreTestHooks() {
			tc.Hooks.PreTest = common.Hooks.PreTest
		}

		if !tc.HasPostClaimConversionHooks() {
			tc.Hooks.PostClaimConversion = common.Hooks.PostClaimConversion
		}

		if !tc.HasPostTestHooks() {
			tc.Hooks.PostTest = common.Hooks.PostTest
		}
	}

	// Merge assertions per engine: if common has assertions for an engine and the test case does not, use common's.
	if common.Assertions.HasAssertionsXprin() && !tc.HasAssertionsXprin() {
		tc.Assertions.Xprin = make([]AssertionXprin, len(common.Assertions.Xprin))
		copy(tc.Assertions.Xprin, common.Assertions.Xprin)
	}

	if common.Assertions.HasAssertionsErrors() && !tc.HasAssertionsErrors() {
		tc.Assertions.Errors = make([]AssertionError, len(common.Assertions.Errors))
		copy(tc.Assertions.Errors, common.Assertions.Errors)
	}

	if common.Assertions.HasAssertionsDiff() && !tc.HasAssertionsDiff() {
		tc.Assertions.Diff = make([]AssertionGoldenFile, len(common.Assertions.Diff))
		copy(tc.Assertions.Diff, common.Assertions.Diff)
	}

	if common.Assertions.HasAssertionsDyff() && !tc.HasAssertionsDyff() {
		tc.Assertions.Dyff = make([]AssertionGoldenFile, len(common.Assertions.Dyff))
		copy(tc.Assertions.Dyff, common.Assertions.Dyff)
	}
}

// CheckMandatoryFields checks if all mandatory fields are present in the test case.
func (tc *TestCase) CheckMandatoryFields() error {
	var allErrors []string

	if tc.HasClaim() && tc.HasXR() {
		allErrors = append(allErrors, "conflicting fields: both 'claim' and 'xr' are specified, but only one is allowed")
	}

	if !tc.HasClaim() && !tc.HasXR() {
		allErrors = append(allErrors, "missing mandatory field: either 'claim' or 'xr' must be specified (it can be specified either in the test case or in the common inputs)")
	}

	if tc.Options.IsSkipRender() {
		// Nothing renders, so nothing uses the composition and the functions, and there is nothing to check without validate
		if tc.Options.IsSkipValidate() {
			allErrors = append(allErrors, "options.skip-render cannot be used with options.skip-validate: there would be nothing to check")
		}
	} else {
		if tc.Inputs.Composition == "" {
			allErrors = append(allErrors, "missing mandatory field: composition (it can be specified either in the test case or in the common inputs)")
		}

		if tc.Inputs.Functions == "" {
			allErrors = append(allErrors, "missing mandatory field: functions (it can be specified either in the test case or in the common inputs)")
		}
	}

	if len(allErrors) > 0 {
		return fmt.Errorf("%s", strings.Join(allErrors, "\n    "))
	}

	return nil
}
