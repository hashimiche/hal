package cmd

import (
	"fmt"
	"os/exec"
	"strings"
	"time"

	"hal/internal/global"

	"github.com/spf13/cobra"
)

const (
	statusEnabledColor  = "\033[32m"
	statusDisabledColor = "\033[97m"
	statusColorReset    = "\033[0m"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show the global status of all HAL deployments",
	Long: `Displays a high-level overview of which HashiCorp products are currently running locally.

With --json, prints the live lab snapshot as a single JSON document on stdout
and nothing else (no banner, no colors). Errors go to stderr with a non-zero exit.`,
	Annotations: global.MCPReadOnlyAnnotations(),
	Run: func(cmd *cobra.Command, args []string) {
		if statusJSON {
			if code := runStatusJSON(cmd.OutOrStdout(), cmd.ErrOrStderr(), statusJSONRuntime); code != 0 {
				statusJSONRuntime.exit(code)
			}
			return
		}

		engine, err := global.DetectEngine()
		if err != nil {
			fmt.Printf("❌ Error: %v\n", err)
			return
		}

		if debug {
			fmt.Println("[DEBUG] Reading global state to determine status...")
		}

		obsRunning := checkContainer(engine, "hal-grafana")
		obsEndpoint := "-"
		if obsRunning {
			obsEndpoint = "multiple (see components)"
		}

		type svcStatus struct {
			name      string
			container string
			running   bool
			endpoint  string
			version   string
		}

		services := []svcStatus{
			{name: "AAP", container: "hal-aap", running: checkContainer(engine, "hal-aap"), endpoint: "https://aap.localhost"},
			{name: "Consul", container: "hal-consul", running: checkContainer(engine, "hal-consul"), endpoint: "http://consul.localhost:8500"},
			{name: "Vault", container: "hal-vault", running: checkContainer(engine, "hal-vault"), endpoint: "http://vault.localhost:8200"},
			{name: "Nomad", container: "hal-nomad", running: checkMultipass("hal-nomad"), endpoint: "Multipass VM"},
			{name: "Boundary", container: "hal-boundary", running: checkContainer(engine, "hal-boundary"), endpoint: "http://boundary.localhost:9200"},
			{name: "TFE", container: "hal-tfe", running: checkContainer(engine, "hal-tfe"), endpoint: "https://tfe.localhost:8443"},
			{name: "Observability", container: "hal-grafana", running: obsRunning, endpoint: obsEndpoint},
		}

		if containerExists(engine, "hal-tfe-bis") {
			twinSvc := svcStatus{
				name:      "TFE (twin)",
				container: "hal-tfe-bis",
				running:   checkContainer(engine, "hal-tfe-bis"),
				endpoint:  "https://tfe-bis.localhost:9443",
			}

			inserted := false
			orderedServices := make([]svcStatus, 0, len(services)+1)
			for _, svc := range services {
				orderedServices = append(orderedServices, svc)
				if svc.name == "TFE" {
					orderedServices = append(orderedServices, twinSvc)
					inserted = true
				}
			}

			if inserted {
				services = orderedServices
			} else {
				services = append(services, twinSvc)
			}
		}

		for i := range services {
			if services[i].running {
				services[i].version = resolveProductVersion(engine, services[i].name, services[i].container)
			} else {
				services[i].version = "-"
			}
		}

		runningCount := 0
		fmt.Println("HAL Global Deployment Status")
		fmt.Println("===============================")
		fmt.Printf("Engine: %s\n", engine)
		fmt.Printf("Updated: %s\n", time.Now().Format("2006-01-02 15:04:05"))
		fmt.Println("-------------------------------")
		fmt.Printf("%-13s %-13s %-31s %s\n", "Product", "State", "Endpoint", "Version")
		fmt.Println("-------------------------------")
		for _, svc := range services {
			icon := "⚪"
			state := "Not Deployed"
			if svc.running {
				icon = "🟢"
				state = "Running"
				runningCount++
			}
			fmt.Printf("%s %-13s %-13s %-31s %s\n", icon, svc.name, state, svc.endpoint, svc.version)
			printProductFeatureStatus(engine, svc.name, svc.running)
		}

		fmt.Println("-------------------------------")
		fmt.Printf("Summary: %d/%d products running\n", runningCount, len(services))
		if usage, usageErr := global.GetEngineUsage(engine); usageErr == nil {
			trackedMachineCPU := toMachineCPUPercentStatus(usage.ContainerCPUPercent, usage.CPUs)
			fmt.Printf("%s:  %d CPU / %s RAM | engine live %.1f%% CPU / %s RAM pressure (%s)\n", strings.Title(engine), usage.CPUs, formatStatusMemory(usage.MemoryMB), usage.LiveCPUPercent, formatStatusMemory(usage.LiveMemMB), usage.LiveSource)
			fmt.Printf("         engine raw used: %s RAM\n", formatStatusMemory(usage.LiveMemRawMB))
			fmt.Printf("         tracked containers: %.1f%% CPU(sum) ~= %.1f%% machine / %s RAM across %d containers\n", usage.ContainerCPUPercent, trackedMachineCPU, formatStatusMemory(usage.ContainerMemMB), usage.ContainerCount)
		}
		fmt.Println("💡 Tip: Run 'hal <product> create' to start a stack, or 'hal <product> status' for deeper health.")
	},
}

func formatStatusMemory(memoryMB int) string {
	if memoryMB >= 1024 {
		return fmt.Sprintf("%.2f GiB", float64(memoryMB)/1024.0)
	}
	return fmt.Sprintf("%d MiB", memoryMB)
}

func toMachineCPUPercentStatus(containerCPUSum float64, cpus int) float64 {
	if cpus <= 0 {
		return 0
	}
	return containerCPUSum / float64(cpus)
}

func printVaultFeatureStatus(engine string) {
	featureStates := []struct {
		name   string
		status string
	}{
		{name: "audit", status: resolveVaultAuditStatus(engine)},
		{name: "pki-pqc", status: global.PQCPKIReadiness()},
		{name: "pki-agility", status: global.CryptoAgilityReadiness()},
		{name: "k8s", status: boolState(checkContainer(engine, "kind-control-plane"))},
		{name: "jwt", status: boolState(checkContainer(engine, "hal-gitlab"))},
		{name: "ldap", status: boolState(checkContainer(engine, "hal-openldap"))},
		{name: "database", status: ""},
		{name: "oidc", status: boolState(checkContainer(engine, "hal-authentik-server"))},
		{name: "agentic-iam", status: boolState(checkContainer(engine, global.AgenticIAMChatContainer) && checkContainer(engine, global.AgenticIAMAgentContainer))},
	}

	for _, f := range featureStates {
		if f.name == "database" {
			fmt.Println("   ↳ database")
			fmt.Printf("      ↳ %-8s %s\n", "mariadb", colorizeFeatureState(boolState((checkContainer(engine, "hal-vault-mariadb") && global.VaultDatabaseUsesMariaDB()) || checkContainer(engine, "hal-vault-postgres"))))
			fmt.Printf("      ↳ %-8s %s\n", "oracle", colorizeFeatureState(boolState(checkContainer(engine, "hal-vault-oracle-db"))))
			continue
		}
		fmt.Printf("   ↳ %-11s %s\n", f.name, colorizeFeatureState(f.status))
	}
}

func printProductFeatureStatus(engine, productName string, running bool) {
	switch productName {
	case "Vault":
		printVaultFeatureStatus(engine)
	case "Boundary":
		fmt.Printf("   ↳ %-8s %s\n", "mariadb", colorizeFeatureState(boolState(checkContainer(engine, "hal-boundary-target-mariadb"))))
		fmt.Printf("   ↳ %-8s %s\n", "ssh", colorizeFeatureState(boolState(checkMultipass("hal-boundary-ssh"))))
	case "TFE":
		printTFEFeatureStatus(engine, false)
	case "TFE (twin)":
		printTFEFeatureStatus(engine, true)
	case "Nomad":
		fmt.Printf("   ↳ %-8s %s\n", "job", colorizeFeatureState(boolState(checkMultipass("hal-nomad"))))
	case "Consul":
		fmt.Printf("   ↳ %-8s %s\n", "core", colorizeFeatureState(boolState(running)))
	case "AAP":
		fmt.Printf("   ↳ %-8s %s\n", "core", colorizeFeatureState(boolState(running)))
	case "Observability":
		printObsFeatureStatus(engine)
	}
}

func printTFEFeatureStatus(engine string, twin bool) {
	tfeContainer := "hal-tfe"
	apiContainer := "hal-tfe-api"
	agentContainer := "hal-tfe-agent"
	if twin {
		tfeContainer = "hal-tfe-bis"
		apiContainer = "hal-tfe-bis-api"
		agentContainer = "hal-tfe-bis-agent"
	}

	tfeUp := checkContainer(engine, tfeContainer)
	fmt.Printf("   ↳ %-12s %s\n", "api-workflow", colorizeFeatureState(boolState(tfeUp && checkContainer(engine, apiContainer))))
	fmt.Printf("   ↳ %-12s %s\n", "vcs-workflow", colorizeFeatureState(boolState(tfeUp && checkContainer(engine, "hal-gitlab"))))
	fmt.Printf("   ↳ %-12s %s\n", "agent", colorizeFeatureState(boolState(tfeUp && checkContainer(engine, agentContainer))))
}

func printObsFeatureStatus(engine string) {
	features := []struct {
		name      string
		container string
		endpoint  string
	}{
		{name: "grafana", container: "hal-grafana", endpoint: "http://grafana.localhost:3000"},
		{name: "prometheus", container: "hal-prometheus", endpoint: "http://prometheus.localhost:9090"},
		{name: "loki", container: "hal-loki", endpoint: "http://loki.localhost:3100/ready"},
	}

	for _, f := range features {
		enabled := checkContainer(engine, f.container)
		if enabled {
			fmt.Printf("   ↳ %-10s %s\n", f.name, colorizeFeatureStateWithEndpoint("enabled", f.endpoint))
		} else {
			fmt.Printf("   ↳ %-10s %s\n", f.name, colorizeFeatureState("disabled"))
		}
	}
}

func colorizeFeatureState(state string) string {
	switch state {
	case "enabled":
		return statusEnabledColor + state + statusColorReset
	case "disabled":
		return statusDisabledColor + state + statusColorReset
	default:
		return state
	}
}

func colorizeFeatureStateWithEndpoint(state, endpoint string) string {
	return fmt.Sprintf("%s (%s)", colorizeFeatureState(state), endpoint)
}

func boolState(enabled bool) string {
	if enabled {
		return "enabled"
	}
	return "disabled"
}

func resolveVaultAuditStatus(engine string) string {
	if !checkContainer(engine, "hal-vault") {
		return "disabled"
	}

	out, err := exec.Command(
		engine,
		"exec",
		"-e",
		"VAULT_ADDR=http://127.0.0.1:8200",
		"-e",
		"VAULT_TOKEN=root",
		"hal-vault",
		"vault",
		"audit",
		"list",
		"-format=json",
	).Output()
	if err != nil {
		return "unknown"
	}

	trimmed := strings.TrimSpace(string(out))
	if trimmed == "{}" || trimmed == "" {
		return "disabled"
	}

	return "enabled"
}

func resolveProductVersion(engine, productName, container string) string {
	if productName == "Nomad" {
		return "Multipass"
	}

	imageRef := getContainerImageRef(engine, container)
	if imageRef == "" {
		return "unknown"
	}

	version := imageRef
	if strings.Contains(imageRef, ":") {
		parts := strings.Split(imageRef, ":")
		version = parts[len(parts)-1]
	}

	if productName == "Vault" {
		edition := "CE"
		lower := strings.ToLower(imageRef)
		if strings.Contains(lower, "enterprise") || strings.Contains(lower, "-ent") || strings.Contains(lower, ":ent") {
			edition = "Enterprise"
		}
		return fmt.Sprintf("%s (%s)", version, edition)
	}

	return version
}

func getContainerImageRef(engine, name string) string {
	out, err := exec.Command(engine, "inspect", "-f", "{{.Config.Image}}", name).Output()
	if err != nil {
		return ""
	}

	return strings.TrimSpace(string(out))
}

func containerExists(engine, name string) bool {
	err := exec.Command(engine, "inspect", name).Run()
	return err == nil
}

// Helper to silently check if a container exists and is running
func checkContainer(engine, name string) bool {
	out, err := exec.Command(engine, "ps", "-q", "-f", fmt.Sprintf("name=^%s$", name)).Output()
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(out)) != ""
}

// Helper to silently check if a Multipass VM is running
func checkMultipass(name string) bool {
	out, err := exec.Command("multipass", "info", name, "--format", "csv").Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(out), "Running")
}

func init() {
	statusCmd.Flags().BoolVar(&statusJSON, "json", false, "Print the lab status snapshot as JSON (stdout carries only the JSON)")
	rootCmd.AddCommand(statusCmd)
}
