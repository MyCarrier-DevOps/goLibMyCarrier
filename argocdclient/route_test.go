package argocdclient

import "testing"

// TestRouteInstance covers the 5 routing rules + the "-preprod" carve-out
// and the empty-input default. Each row pins observable behavior for one
// app-name shape; new app-name patterns should add a row here before the
// routing logic is extended.
func TestRouteInstance(t *testing.T) {
	tests := []struct {
		name    string
		appName string
		want    Instance
	}{
		// Offload pattern (priority 1) — feature offloads always land on dev.
		{
			name:    "offload feature lands on dev",
			appName: "mycarrier-frontend-offload-feature20",
			want:    InstanceDev,
		},
		{
			name:    "offload single-token svc",
			appName: "order-offload-feature7",
			want:    InstanceDev,
		},

		// Legacy dev/preprod prefix → mgmt.
		{
			name:    "legacy development-dev prefix → mgmt",
			appName: "development-dev-mycarrier-frontend",
			want:    InstanceMgmt,
		},
		{
			name:    "legacy development-preprod prefix → mgmt",
			appName: "development-preprod-mycarrier-frontend",
			want:    InstanceMgmt,
		},

		// Retired development-lab-* names (labs moved to the labs cluster) → dev.
		{
			name:    "retired development-lab-dev prefix → dev",
			appName: "development-lab-dev-pythonexample",
			want:    InstanceDev,
		},
		{
			name:    "retired development-lab-preprod prefix → dev",
			appName: "development-lab-preprod-pythonexample",
			want:    InstanceDev,
		},
		{name: "retired development-lab-dev-x → dev", appName: "development-lab-dev-x", want: InstanceDev},
		{name: "retired lab-dev mixed case → dev", appName: "Development-Lab-Dev-X", want: InstanceDev},
		{
			name:    "lab offload still dev",
			appName: "development-lab-dev-pythonexample-offload-feature1",
			want:    InstanceDev,
		},
		{
			name:    "lab-preprod offload still dev",
			appName: "development-lab-preprod-pythonexample-offload-feature1",
			want:    InstanceDev,
		},
		{name: "unknown lab env → dev", appName: "development-lab-x", want: InstanceDev},
		{name: "labs-lab-dev prefix → mgmt", appName: "labs-lab-dev-pythonexample", want: InstanceMgmt},
		{name: "labs-lab-preprod prefix → mgmt", appName: "labs-lab-preprod-pythonexample", want: InstanceMgmt},
		{name: "labs-lab-preprod mixed case → mgmt", appName: "Labs-Lab-Preprod-X", want: InstanceMgmt},
		{
			name:    "labs-lab-dev offload still dev",
			appName: "labs-lab-dev-x-offload-feature1",
			want:    InstanceDev,
		},
		{name: "unknown labs prefix → dev", appName: "labs-x", want: InstanceDev},

		// The retired production-csp prefix matches no rule: it falls through to
		// the suffix rules (-prod → prod, otherwise dev).
		{
			name:    "retired production-csp-prod prefix → dev",
			appName: "production-csp-prod-mycarrier-frontend",
			want:    InstanceDev,
		},
		{
			name:    "retired production-csp-prod -prod suffix → prod",
			appName: "production-csp-prod-x-prod",
			want:    InstanceProd,
		},
		{
			name:    "retired production-csp-prod -preprod suffix → dev",
			appName: "production-csp-prod-x-preprod",
			want:    InstanceDev,
		},
		{
			name:    "retired production-csp-prod offload still dev",
			appName: "production-csp-prod-x-offload-feature1",
			want:    InstanceDev,
		},
		{name: "retired production-csp mixed case → dev", appName: "Production-CSP-Prod-X", want: InstanceDev},

		// Renamed cluster (DEVOPS-317): production-{env}- → mgmt.
		{name: "renamed production-prod → mgmt", appName: "production-prod-example", want: InstanceMgmt},
		{name: "renamed production-dev → mgmt", appName: "production-dev-x", want: InstanceMgmt},
		{name: "renamed production-preprod → mgmt", appName: "production-preprod-x", want: InstanceMgmt},
		// The production-env prefix rule precedes the -prod suffix rule.
		{name: "order: production-prod-x-prod → mgmt", appName: "production-prod-x-prod", want: InstanceMgmt},
		{name: "order: production-dev-x-prod → mgmt", appName: "production-dev-x-prod", want: InstanceMgmt},
		{name: "renamed uppercase → mgmt", appName: "Production-Prod-X", want: InstanceMgmt},
		{name: "renamed offload still dev", appName: "production-prod-x-offload-feature1", want: InstanceDev},
		{name: "retired production-csp-dev → dev", appName: "production-csp-dev-x", want: InstanceDev},
		{name: "retired production-csp- alone → dev", appName: "production-csp-", want: InstanceDev},
		{name: "production- alone → dev", appName: "production-", want: InstanceDev},
		{name: "production-prod- alone → mgmt", appName: "production-prod-", want: InstanceMgmt},
		{name: "production-prod no trailing dash ends -prod → prod", appName: "production-prod", want: InstanceProd},
		{name: "production-x unknown env → dev", appName: "production-x", want: InstanceDev},
		{name: "mc-environment {svc}-prod unaffected → prod", appName: "example-prod", want: InstanceProd},
		{name: "mc-environment {svc}-preprod unaffected → dev", appName: "example-preprod", want: InstanceDev},
		{name: "unknown production-* with -prod suffix → prod", appName: "production-foo-prod", want: InstanceProd},

		// New mc-environment scheme prod (suffix-based) → prod.
		{
			name:    "new-scheme -prod suffix → prod",
			appName: "mycarrier-frontend-prod",
			want:    InstanceProd,
		},
		{
			name:    "new-scheme -prod suffix single-token → prod",
			appName: "order-prod",
			want:    InstanceProd,
		},

		// Carve-out: -preprod must NOT match the -prod rule.
		{
			name:    "new-scheme -preprod carve-out → dev",
			appName: "mycarrier-frontend-preprod",
			want:    InstanceDev,
		},

		// Default fallback for the new mc-environment scheme.
		{
			name:    "new-scheme -dev → dev (default)",
			appName: "mycarrier-frontend-dev",
			want:    InstanceDev,
		},
		{
			name:    "new-scheme feature (no offload substring) → dev",
			appName: "mycarrier-frontend-feature20",
			want:    InstanceDev,
		},

		// Empty input → dev (documented default).
		{
			name:    "empty appName returns InstanceDev",
			appName: "",
			want:    InstanceDev,
		},

		// Case-normalization parity with deploy-reporter / DeployVerifier.
		{
			name:    "mixed-case input normalizes",
			appName: "Development-Dev-Mycarrier-Frontend",
			want:    InstanceMgmt,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := RouteInstance(tt.appName)
			if got != tt.want {
				t.Errorf("RouteInstance(%q) = %v (%s), want %v (%s)",
					tt.appName, got, got, tt.want, tt.want)
			}
		})
	}
}

// TestInstance_String pins the stringer output. The exact strings are
// consumed as env-var suffix lookups (e.g. ARGOCD_SERVER_DEV) and metric
// labels, so they're part of the public surface.
func TestInstance_String(t *testing.T) {
	tests := []struct {
		name string
		in   Instance
		want string
	}{
		{name: "dev", in: InstanceDev, want: "DEV"},
		{name: "mgmt", in: InstanceMgmt, want: "MGMT"},
		{name: "prod", in: InstanceProd, want: "PROD"},
		{name: "unknown returns UNKNOWN", in: Instance(99), want: "UNKNOWN"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.in.String(); got != tt.want {
				t.Errorf("Instance(%d).String() = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
