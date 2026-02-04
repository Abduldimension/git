# Sysdig Admission Controller Test Suite

This test suite is designed to validate 10 core security use cases using the Sysdig Admission Controller. It includes Sysdig Secure policy definitions (in JSON format) and Kubernetes manifests to test each scenario.

## Use Cases

1.  **Severities and Threats**: Fails if an image has high or critical vulnerabilities.
2.  **CVE Deny List**: Fails if specific blacklisted CVEs are found.
3.  **Default User**: Fails if the image is configured to run as `root`.
4.  **Image Label**: Fails if the `VSAD` label is not present in the image metadata.
5.  **Environment Variables**: Fails if sensitive environment variables like `AWS_TOKEN` are present.
6.  **Recommended Instructions**: Fails if the `ADD` instruction is used in the image history.
7.  **Package Manager Instructions**: Fails if package manager commands (`apt-get`, `yum`, etc.) are found in the image history.
8.  **Sensitive Information and Secrets**: Fails if the image metadata contains sensitive information (e.g., AWS keys).
9.  **Package Deny List**: Fails if blacklisted packages (e.g., `netcat`) are present.
10. **Image Creation Date**: Fails if the image was created less than 1 day ago.

## Directory Structure

- `policies/`: Contains the Sysdig Secure policy definitions in JSON format.
- `manifests/`: Contains Kubernetes Pod manifests for testing (includes both `fail` and `pass` cases).

## How to Use

### 1. Apply Policies to Sysdig Secure
Use the Sysdig Secure API or the UI to import the policies found in the `policies/` directory.

Example using `curl`:
```bash
curl -X POST "https://secure.sysdig.com/api/scanning/v1/policies" \
  -H "Authorization: Bearer <YOUR_API_TOKEN>" \
  -H "Content-Type: application/json" \
  -d @policies/1-severities-threats.json
```

### 2. Deploy the Admission Controller
Ensure the Sysdig Admission Controller is installed and configured in your Kubernetes cluster, pointing to your Sysdig Secure instance.

### 3. Run Validation Tests
Apply the manifests to your cluster and observe if they are admitted or blocked.

```bash
# This should be blocked if the policy is active
kubectl apply -f manifests/1-severities-threats-test.yaml
```

Check the events or the Admission Controller logs to see the rejection message.

```bash
kubectl get events --sort-by='.metadata.creationTimestamp'
```

## Note on Test Images
Some manifests use placeholder images (e.g., `my-custom-image:labeled`) to demonstrate the intent. For a complete end-to-end test, you should build these images with the corresponding properties (labels, env vars, etc.) and push them to a registry accessible by your cluster.
