//go:build e2e
// +build e2e

/*
Copyright 2026.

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

package e2e

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/zjleblanc/open-flake/operator/test/utils"
)

// namespace where the project is deployed in
const namespace = "openflake-operator-system"

// serviceAccountName created for the project
const serviceAccountName = "openflake-operator-controller-manager"

// metricsServiceName is the name of the metrics service of the project
const metricsServiceName = "openflake-operator-controller-manager-metrics-service"

// metricsRoleBindingName is the name of the RBAC that will be created to allow get the metrics data
const metricsRoleBindingName = "openflake-operator-metrics-binding"

var _ = Describe("Manager", Ordered, func() {
	var controllerPodName string

	// Before running the tests, set up the environment by creating the namespace,
	// enforce the restricted security policy to the namespace, installing CRDs,
	// and deploying the controller.
	BeforeAll(func() {
		By("creating manager namespace")
		cmd := exec.Command("kubectl", "create", "ns", namespace)
		_, err := utils.Run(cmd)
		Expect(err).NotTo(HaveOccurred(), "Failed to create namespace")

		By("labeling the namespace to enforce the restricted security policy")
		cmd = exec.Command("kubectl", "label", "--overwrite", "ns", namespace,
			"pod-security.kubernetes.io/enforce=restricted")
		_, err = utils.Run(cmd)
		Expect(err).NotTo(HaveOccurred(), "Failed to label namespace with restricted policy")

		By("installing CRDs")
		cmd = exec.Command("make", "install")
		_, err = utils.Run(cmd)
		Expect(err).NotTo(HaveOccurred(), "Failed to install CRDs")

		By("deploying the controller-manager")
		cmd = exec.Command("make", "deploy", fmt.Sprintf("IMG=%s", managerImage))
		_, err = utils.Run(cmd)
		Expect(err).NotTo(HaveOccurred(), "Failed to deploy the controller-manager")

		// The metrics test binds the optional metrics-reader ClusterRole, which is
		// not part of the default install (ADR 0012).
		By("installing the optional user roles")
		cmd = exec.Command("make", "deploy-user-roles")
		_, err = utils.Run(cmd)
		Expect(err).NotTo(HaveOccurred(), "Failed to install the optional user roles")
	})

	// After all tests have been executed, clean up by undeploying the controller, uninstalling CRDs,
	// and deleting the namespace.
	AfterAll(func() {
		By("cleaning up the curl pod for metrics")
		cmd := exec.Command("kubectl", "delete", "pod", "curl-metrics", "-n", namespace)
		_, _ = utils.Run(cmd)

		By("removing the optional user roles")
		cmd = exec.Command("make", "undeploy-user-roles")
		_, _ = utils.Run(cmd)

		By("undeploying the controller-manager")
		cmd = exec.Command("make", "undeploy")
		_, _ = utils.Run(cmd)

		By("uninstalling CRDs")
		cmd = exec.Command("make", "uninstall")
		_, _ = utils.Run(cmd)

		By("removing manager namespace")
		cmd = exec.Command("kubectl", "delete", "ns", namespace)
		_, _ = utils.Run(cmd)
	})

	// After each test, check for failures and collect logs, events,
	// and pod descriptions for debugging.
	AfterEach(func() {
		specReport := CurrentSpecReport()
		if specReport.Failed() {
			By("Fetching controller manager pod logs")
			cmd := exec.Command("kubectl", "logs", controllerPodName, "-n", namespace)
			controllerLogs, err := utils.Run(cmd)
			if err == nil {
				_, _ = fmt.Fprintf(GinkgoWriter, "Controller logs:\n %s", controllerLogs)
			} else {
				_, _ = fmt.Fprintf(GinkgoWriter, "Failed to get Controller logs: %s", err)
			}

			By("Fetching Kubernetes events")
			cmd = exec.Command("kubectl", "get", "events", "-n", namespace, "--sort-by=.lastTimestamp")
			eventsOutput, err := utils.Run(cmd)
			if err == nil {
				_, _ = fmt.Fprintf(GinkgoWriter, "Kubernetes events:\n%s", eventsOutput)
			} else {
				_, _ = fmt.Fprintf(GinkgoWriter, "Failed to get Kubernetes events: %s", err)
			}

			By("Fetching curl-metrics logs")
			cmd = exec.Command("kubectl", "logs", "curl-metrics", "-n", namespace)
			metricsOutput, err := utils.Run(cmd)
			if err == nil {
				_, _ = fmt.Fprintf(GinkgoWriter, "Metrics logs:\n %s", metricsOutput)
			} else {
				_, _ = fmt.Fprintf(GinkgoWriter, "Failed to get curl-metrics logs: %s", err)
			}

			By("Fetching controller manager pod description")
			cmd = exec.Command("kubectl", "describe", "pod", controllerPodName, "-n", namespace)
			podDescription, err := utils.Run(cmd)
			if err == nil {
				fmt.Println("Pod description:\n", podDescription)
			} else {
				fmt.Println("Failed to describe controller pod")
			}
		}
	})

	SetDefaultEventuallyTimeout(2 * time.Minute)
	SetDefaultEventuallyPollingInterval(time.Second)

	Context("Manager", func() {
		It("should run successfully", func() {
			By("validating that the controller-manager pod is running as expected")
			verifyControllerUp := func(g Gomega) {
				By("getting the name of the controller-manager pod")
				cmd := exec.Command("kubectl", "get",
					"pods", "-l", "control-plane=controller-manager",
					"-o", "go-template={{ range .items }}"+
						"{{ if not .metadata.deletionTimestamp }}"+
						"{{ .metadata.name }}"+
						"{{ \"\\n\" }}{{ end }}{{ end }}",
					"-n", namespace,
				)

				podOutput, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred(), "Failed to retrieve controller-manager pod information")
				podNames := utils.GetNonEmptyLines(podOutput)
				g.Expect(podNames).To(HaveLen(1), "expected 1 controller pod running")
				controllerPodName = podNames[0]
				g.Expect(controllerPodName).To(ContainSubstring("controller-manager"))

				By("validating the pod's status")
				cmd = exec.Command("kubectl", "get",
					"pods", controllerPodName, "-o", "jsonpath={.status.phase}",
					"-n", namespace,
				)
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal("Running"), "Incorrect controller-manager pod status")
			}
			Eventually(verifyControllerUp).Should(Succeed())
		})

		It("should ensure the metrics endpoint is serving metrics", func() {
			By("creating a ClusterRoleBinding for the service account to allow access to metrics")
			cmd := exec.Command("kubectl", "create", "clusterrolebinding", metricsRoleBindingName,
				"--clusterrole=openflake-operator-metrics-reader",
				fmt.Sprintf("--serviceaccount=%s:%s", namespace, serviceAccountName),
			)
			_, err := utils.Run(cmd)
			Expect(err).NotTo(HaveOccurred(), "Failed to create ClusterRoleBinding")

			By("validating that the metrics service is available")
			cmd = exec.Command("kubectl", "get", "service", metricsServiceName, "-n", namespace)
			_, err = utils.Run(cmd)
			Expect(err).NotTo(HaveOccurred(), "Metrics service should exist")

			By("getting the service account token")
			token, err := serviceAccountToken()
			Expect(err).NotTo(HaveOccurred())
			Expect(token).NotTo(BeEmpty())

			By("ensuring the controller pod is ready")
			verifyControllerPodReady := func(g Gomega) {
				cmd := exec.Command("kubectl", "get", "pod", controllerPodName, "-n", namespace,
					"-o", "jsonpath={.status.conditions[?(@.type=='Ready')].status}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal(condTrue), "Controller pod not ready")
			}
			Eventually(verifyControllerPodReady, 3*time.Minute, time.Second).Should(Succeed())

			By("verifying that the controller manager is serving the metrics server")
			verifyMetricsServerStarted := func(g Gomega) {
				cmd := exec.Command("kubectl", "logs", controllerPodName, "-n", namespace)
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(ContainSubstring("Serving metrics server"),
					"Metrics server not yet started")
			}
			Eventually(verifyMetricsServerStarted, 3*time.Minute, time.Second).Should(Succeed())

			// +kubebuilder:scaffold:e2e-metrics-webhooks-readiness

			By("creating the curl-metrics pod to access the metrics endpoint")
			cmd = exec.Command("kubectl", "run", "curl-metrics", "--restart=Never",
				"--namespace", namespace,
				"--image=curlimages/curl:latest",
				"--overrides",
				fmt.Sprintf(`{
					"spec": {
						"containers": [{
							"name": "curl",
							"image": "curlimages/curl:latest",
							"command": ["/bin/sh", "-c"],
							"args": [
								"for i in $(seq 1 30); do curl -v -k -H 'Authorization: Bearer %s' https://%s.%s.svc.cluster.local:8443/metrics && exit 0 || sleep 2; done; exit 1"
							],
							"securityContext": {
								"readOnlyRootFilesystem": true,
								"allowPrivilegeEscalation": false,
								"capabilities": {
									"drop": ["ALL"]
								},
								"runAsNonRoot": true,
								"runAsUser": 1000,
								"seccompProfile": {
									"type": "RuntimeDefault"
								}
							}
						}],
						"serviceAccountName": "%s"
					}
				}`, token, metricsServiceName, namespace, serviceAccountName))
			_, err = utils.Run(cmd)
			Expect(err).NotTo(HaveOccurred(), "Failed to create curl-metrics pod")

			By("waiting for the curl-metrics pod to complete.")
			verifyCurlUp := func(g Gomega) {
				cmd := exec.Command("kubectl", "get", "pods", "curl-metrics",
					"-o", "jsonpath={.status.phase}",
					"-n", namespace)
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal("Succeeded"), "curl pod in wrong status")
			}
			Eventually(verifyCurlUp, 5*time.Minute).Should(Succeed())

			By("getting the metrics by checking curl-metrics logs")
			verifyMetricsAvailable := func(g Gomega) {
				metricsOutput, err := getMetricsOutput()
				g.Expect(err).NotTo(HaveOccurred(), "Failed to retrieve logs from curl pod")
				g.Expect(metricsOutput).NotTo(BeEmpty())
				g.Expect(metricsOutput).To(ContainSubstring("< HTTP/1.1 200 OK"))
			}
			Eventually(verifyMetricsAvailable, 2*time.Minute).Should(Succeed())
		})

		// +kubebuilder:scaffold:e2e-webhooks-checks

		// TODO: Customize the e2e test suite with scenarios specific to your project.
		// Consider applying sample/CR(s) and check their status and/or verifying
		// the reconciliation by using the metrics, i.e.:
		// metricsOutput, err := getMetricsOutput()
		// Expect(err).NotTo(HaveOccurred(), "Failed to retrieve logs from curl pod")
		// Expect(metricsOutput).To(ContainSubstring(
		//    fmt.Sprintf(`controller_runtime_reconcile_total{controller="%s",result="success"} 1`,
		//    strings.ToLower(<Kind>),
		// ))
	})

	// OpenFlake end-to-end: the operator must bring up a working OpenFlake.
	// Requires locally built app images loaded into kind (the released images
	// may predate OPENFLAKE_BACKEND_HOST), passed through the environment:
	//   OPENFLAKE_E2E_BACKEND_IMAGE, OPENFLAKE_E2E_FRONTEND_IMAGE
	Context("OpenFlake", func() {
		const (
			ofNamespace = "openflake-e2e"
			ofName      = "e2e"
		)

		BeforeEach(func() {
			if os.Getenv("OPENFLAKE_E2E_BACKEND_IMAGE") == "" || os.Getenv("OPENFLAKE_E2E_FRONTEND_IMAGE") == "" {
				Skip("OPENFLAKE_E2E_BACKEND_IMAGE and OPENFLAKE_E2E_FRONTEND_IMAGE must be set")
			}
		})

		AfterAll(func() {
			By("collecting OpenFlake diagnostics")
			for _, args := range [][]string{
				{"get", "openflake", ofName, "-n", ofNamespace, "-o", "yaml"},
				{"get", "pods", "-n", ofNamespace, "-o", "wide"},
				{"get", "events", "-n", ofNamespace, "--sort-by=.lastTimestamp"},
				{"logs", "-n", ofNamespace, "-l", "app.kubernetes.io/component=backend", "--tail=80"},
			} {
				if out, err := utils.Run(exec.Command("kubectl", args...)); err == nil {
					_, _ = fmt.Fprintf(GinkgoWriter, "kubectl %v:\n%s\n", args, out)
				}
			}
			_, _ = utils.Run(exec.Command("kubectl", "delete", "ns", ofNamespace, "--ignore-not-found", "--wait=false"))
		})

		It("serves /health/ready through the frontend and reports Available", func() {
			By("creating a namespace that enforces the restricted Pod Security Standard")
			_, err := utils.Run(exec.Command("kubectl", "create", "ns", ofNamespace))
			Expect(err).NotTo(HaveOccurred())
			_, err = utils.Run(exec.Command("kubectl", "label", "--overwrite", "ns", ofNamespace,
				"pod-security.kubernetes.io/enforce=restricted"))
			Expect(err).NotTo(HaveOccurred())

			By("applying an OpenFlake")
			cr := openFlakeManifest(ofNamespace, ofName)
			apply := exec.Command("kubectl", "apply", "-f", "-")
			apply.Stdin = strings.NewReader(cr)
			_, err = utils.Run(apply)
			Expect(err).NotTo(HaveOccurred())

			frontendURL := fmt.Sprintf("http://%s-frontend.%s.svc.cluster.local:8080", ofName, ofNamespace)

			By("waiting for /health/ready to return ready through the frontend Service")
			Eventually(func(g Gomega) {
				out, err := curlFromCluster(ofNamespace, "-fsS", frontendURL+"/health/ready")
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(out).To(ContainSubstring(`"status":"ready"`))
			}, 10*time.Minute, 10*time.Second).Should(Succeed())

			By("checking the ServiceNow-compatible API path reaches the backend (401 = auth required)")
			Eventually(func(g Gomega) {
				out, err := curlFromCluster(ofNamespace, "-s", "-o", "/dev/null", "-w", "%{http_code}",
					frontendURL+"/api/now/table/incident")
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(strings.TrimSpace(out)).To(Equal("401"))
			}, 2*time.Minute, 5*time.Second).Should(Succeed())

			By("expecting Available=True on the resource")
			Eventually(func(g Gomega) {
				out, err := utils.Run(exec.Command("kubectl", "get", "openflake", ofName, "-n", ofNamespace,
					"-o", `jsonpath={.status.conditions[?(@.type=="Available")].status}`))
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(out).To(Equal(condTrue))
			}, 2*time.Minute, 5*time.Second).Should(Succeed())
		})

		kubectlOF := func(args ...string) (string, error) {
			return utils.Run(exec.Command("kubectl", append(args, "-n", ofNamespace)...))
		}
		availableIs := func(want string) {
			Eventually(func(g Gomega) {
				out, err := kubectlOF("get", "openflake", ofName,
					"-o", `jsonpath={.status.conditions[?(@.type=="Available")].status}`)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(out).To(Equal(want))
			}, 5*time.Minute, 5*time.Second).Should(Succeed())
		}

		It("upgrades the backend on the default ReadWriteOnce volume", func() {
			By("changing the backend pod template, as a version bump would")
			_, err := kubectlOF("patch", "openflake", ofName, typeMerge, "-p",
				`{"spec":{"backend":{"env":[{"name":"LOG_LEVEL","value":"DEBUG"}]}}}`)
			Expect(err).NotTo(HaveOccurred())

			By("expecting the rollout to finish: a surged second pod could not mount the RWO claim")
			Eventually(func(g Gomega) {
				strategy, err := kubectlOF("get", "deploy", ofName+"-backend", "-o", "jsonpath={.spec.strategy.type}")
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(strategy).To(Equal("Recreate"))
			}, time.Minute, 2*time.Second).Should(Succeed())
			_, err = kubectlOF("rollout", "status", "deploy/"+ofName+"-backend", "--timeout=4m")
			Expect(err).NotTo(HaveOccurred())
			availableIs(condTrue)
		})

		It("publishes status.url for an ingress and clears it, with the Ingress, when removed", func() {
			By("setting spec.ingress")
			_, err := kubectlOF("patch", "openflake", ofName, typeMerge, "-p",
				`{"spec":{"ingress":{"host":"e2e.example.com"}}}`)
			Expect(err).NotTo(HaveOccurred())
			Eventually(func(g Gomega) {
				out, err := kubectlOF("get", "openflake", ofName, "-o", jsonpathURL)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(out).To(Equal("http://e2e.example.com"))
				_, err = kubectlOF("get", "ingress", ofName)
				g.Expect(err).NotTo(HaveOccurred())
			}, 2*time.Minute, 3*time.Second).Should(Succeed())

			By("clearing spec.ingress")
			_, err = kubectlOF("patch", "openflake", ofName, "--type=json", "-p",
				`[{"op":"remove","path":"/spec/ingress"}]`)
			Expect(err).NotTo(HaveOccurred())
			Eventually(func(g Gomega) {
				_, err := kubectlOF("get", "ingress", ofName)
				g.Expect(err).To(HaveOccurred(), "the Ingress must be deleted")
				out, err := kubectlOF("get", "openflake", ofName, "-o", jsonpathURL)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(out).To(BeEmpty(), "status.url must be cleared")
			}, 2*time.Minute, 3*time.Second).Should(Succeed())
		})

		It("keeps the credentials and database volume when deleted, and adopts them on recreate", func() {
			secretValue := func() string {
				out, err := kubectlOF("get", "secret", ofName+"-credentials",
					"-o", "jsonpath={.data.postgres-password}")
				Expect(err).NotTo(HaveOccurred())
				Expect(out).NotTo(BeEmpty())
				return out
			}
			before := secretValue()

			By("deleting the OpenFlake")
			_, err := kubectlOF("delete", "openflake", ofName, "--wait=true", "--timeout=3m")
			Expect(err).NotTo(HaveOccurred())
			Eventually(func(g Gomega) {
				_, err := kubectlOF("get", "deploy", ofName+"-backend")
				g.Expect(err).To(HaveOccurred())
			}, 2*time.Minute, 3*time.Second).Should(Succeed())

			By("expecting the credentials Secret and the Postgres PVC to remain")
			Expect(secretValue()).To(Equal(before))
			_, err = kubectlOF("get", "pvc", "data-"+ofName+"-postgres-0")
			Expect(err).NotTo(HaveOccurred())

			By("recreating the OpenFlake: the same password must unlock the retained database")
			apply := exec.Command("kubectl", "apply", "-f", "-")
			apply.Stdin = strings.NewReader(openFlakeManifest(ofNamespace, ofName))
			_, err = utils.Run(apply)
			Expect(err).NotTo(HaveOccurred())
			availableIs(condTrue)
			Expect(secretValue()).To(Equal(before))
		})
	})

})

const (
	condTrue    = "True"
	typeMerge   = "--type=merge"
	jsonpathURL = "jsonpath={.status.url}"
)

// openFlakeManifest is the minimal OpenFlake the e2e applies, using locally
// built images.
func openFlakeManifest(ns, name string) string {
	return fmt.Sprintf(`apiVersion: openflake.io/v1alpha1
kind: OpenFlake
metadata:
  name: %s
  namespace: %s
spec:
  version: v0.0.0-e2e
  backend:
    image: %s
  frontend:
    image: %s
`, name, ns, os.Getenv("OPENFLAKE_E2E_BACKEND_IMAGE"), os.Getenv("OPENFLAKE_E2E_FRONTEND_IMAGE"))
}

// curlFromCluster runs curl in a short-lived pod that satisfies the restricted
// Pod Security Standard and returns its output.
//
// The pod is created, polled to completion and read with `kubectl logs` rather
// than run with `kubectl run -i --rm`: attaching to a pod that finishes quickly
// can lose its stdout, which made fast checks look empty.
func curlFromCluster(ns string, curlArgs ...string) (string, error) {
	name := fmt.Sprintf("curl-%d", time.Now().UnixNano())
	overrides := `{"spec":{"securityContext":{"runAsNonRoot":true,"runAsUser":1000,` +
		`"seccompProfile":{"type":"RuntimeDefault"}},"containers":[{"name":"curl",` +
		`"image":"curlimages/curl:latest","command":["curl"],"args":%s,` +
		`"securityContext":{"allowPrivilegeEscalation":false,"capabilities":{"drop":["ALL"]}}}]}}`
	args, _ := json.Marshal(curlArgs)

	if _, err := utils.Run(exec.Command("kubectl", "run", name, "--restart=Never",
		"--namespace", ns, "--image=curlimages/curl:latest",
		"--overrides", fmt.Sprintf(overrides, args))); err != nil {
		return "", err
	}
	defer func() {
		_, _ = utils.Run(exec.Command("kubectl", "delete", "pod", name, "--namespace", ns,
			"--ignore-not-found", "--wait=false"))
	}()

	deadline := time.Now().Add(2 * time.Minute)
	for time.Now().Before(deadline) {
		phase, err := utils.Run(exec.Command("kubectl", "get", "pod", name, "--namespace", ns,
			"-o", "jsonpath={.status.phase}"))
		if phase = strings.TrimSpace(phase); err == nil && (phase == "Succeeded" || phase == "Failed") {
			logs, logErr := utils.Run(exec.Command("kubectl", "logs", name, "--namespace", ns))
			if phase == "Failed" {
				return logs, fmt.Errorf("curl pod failed: %s", logs)
			}
			return logs, logErr
		}
		time.Sleep(time.Second)
	}
	return "", fmt.Errorf("timed out waiting for curl pod %s", name)
}

// serviceAccountToken returns a token for the specified service account in the given namespace.
// It uses the Kubernetes TokenRequest API to generate a token by directly sending a request
// and parsing the resulting token from the API response.
func serviceAccountToken() (string, error) {
	const tokenRequestRawString = `{
		"apiVersion": "authentication.k8s.io/v1",
		"kind": "TokenRequest"
	}`

	By("creating temporary file to store the token request")
	secretName := fmt.Sprintf("%s-token-request", serviceAccountName)
	tokenRequestFile := filepath.Join("/tmp", secretName)
	err := os.WriteFile(tokenRequestFile, []byte(tokenRequestRawString), os.FileMode(0o644))
	if err != nil {
		return "", err
	}

	var out string
	verifyTokenCreation := func(g Gomega) {
		By("executing kubectl command to create the token")
		cmd := exec.Command("kubectl", "create", "--raw", fmt.Sprintf(
			"/api/v1/namespaces/%s/serviceaccounts/%s/token",
			namespace,
			serviceAccountName,
		), "-f", tokenRequestFile)

		output, err := cmd.CombinedOutput()
		g.Expect(err).NotTo(HaveOccurred())

		By("parsing the JSON output to extract the token")
		var token tokenRequest
		err = json.Unmarshal(output, &token)
		g.Expect(err).NotTo(HaveOccurred())

		out = token.Status.Token
	}
	Eventually(verifyTokenCreation).Should(Succeed())

	return out, err
}

// getMetricsOutput retrieves and returns the logs from the curl pod used to access the metrics endpoint.
func getMetricsOutput() (string, error) {
	By("getting the curl-metrics logs")
	cmd := exec.Command("kubectl", "logs", "curl-metrics", "-n", namespace)
	return utils.Run(cmd)
}

// tokenRequest is a simplified representation of the Kubernetes TokenRequest API response,
// containing only the token field that we need to extract.
type tokenRequest struct {
	Status struct {
		Token string `json:"token"`
	} `json:"status"`
}
