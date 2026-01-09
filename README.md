# oidc-token-viewer

`oidc-token-viewer` is a debugging web server designed to authenticate using the OpenID Connect (OIDC) Authorization Code Flow and display the obtained ID Token and Access Token details (raw strings and decoded claims) in a web browser.

It serves as a convenient tool for development and debugging purposes, allowing you to easily verify if tokens from an OIDC provider are issued as expected and if their contents are correct.

## Overview

This tool provides the following functionalities:

*   Initiates an authentication request to an OIDC provider.
*   Exchanges the authorization code for an ID Token and an Access Token.
*   Displays the raw token data and the decoded payload (claims) of the ID Token in the browser.

## Environment Variables

The application requires the following environment variables to be set:

| Environment Variable   | Description                                                                 | Required | Default Value         |
| :--------------------- | :-------------------------------------------------------------------------- | :------- |:----------------------|
| `LISTEN`               | The address for the server to listen on (e.g., `0.0.0.0`)                   | No       | `""` (all interfaces) |
| `PORT`                 | The port number for the server to listen on                                 | No       | `8080`                |
| `OIDC_ISSUER_URL`      | OIDC Provider's Issuer URL (e.g., `https://accounts.google.com`)            | Yes      | `""`                  |
| `OIDC_CLIENT_ID`       | OIDC Client ID                                                              | Yes      | `""`                  |
| `OIDC_CLIENT_SECRET`   | OIDC Client Secret                                                          | Yes      | `""`                  |
| `OIDC_REDIRECT_URL`    | OIDC Redirect URL after authentication (e.g., `http://localhost:8080/callback`) | Yes      | `http://localhost:8080/callback`                    |
| `OIDC_SCOPES`          | Comma-separated list of OIDC scopes (e.g., `openid,profile,email`)          | No       | `openid,profile`      |

**Note:** `OIDC_ISSUER_URL`, `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET`, and `OIDC_REDIRECT_URL` are mandatory. The application will not start if these values are not configured.

## Usage with Docker Image

### 1. Build the Docker Image

From the project's root directory, execute the following command to build the Docker image:

```bash
docker build -t oidc-token-viewer:latest -f docker/app/Dockerfile .
```

### 2. Run the Docker Container

Run the container using the built image. Ensure that all required environment variables, as listed in the "Environment Variables" section, are set.

**Example (using Google as an OIDC provider):**

```bash
docker run --rm -p 8080:8080 \
  -e OIDC_ISSUER_URL="https://accounts.google.com" \
  -e OIDC_CLIENT_ID="YOUR_GOOGLE_CLIENT_ID" \
  -e OIDC_CLIENT_SECRET="YOUR_GOOGLE_CLIENT_SECRET" \
  -e OIDC_REDIRECT_URL="http://localhost:8080/callback" \
  aplulu/oidc-token-viewer:latest
```

*   Replace `YOUR_GOOGLE_CLIENT_ID` and `YOUR_GOOGLE_CLIENT_SECRET` with the actual values obtained when setting up your OIDC client in the Google Cloud Console.
*   The `OIDC_REDIRECT_URL` must match the redirect URI registered with your OIDC provider.

Once the container is running, navigate to `http://localhost:8080` in your browser. You will see a "Login with OIDC" button to initiate the authentication flow.

## Deployment on Kubernetes

Kubernetes manifests for deployment using Kustomize are provided in the `deployments` directory.

*   `base/`: Defines the basic Deployment and Service for the `oidc-token-viewer` application. Environment variables are configured to be read from `ConfigMap` and `Secret` resources.
*   `overlays/development/`: An example of settings for a development environment. It uses `ConfigMapGenerator` and `SecretGenerator` to create the `oidc-config` and `oidc-secret` resources referenced in the base.

### How to Deploy

1.  Edit `deployments/overlays/development/kustomization.yaml` and replace placeholder values for `OIDC_ISSUER_URL`, `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET`, and `OIDC_REDIRECT_URL` with your actual configuration.
    **Note:** `OIDC_CLIENT_ID` and `OIDC_CLIENT_SECRET` are managed by `secretGenerator`. For production environments, it is recommended to follow best practices for Secret management (e.g., using SealedSecrets, ExternalSecrets).
2.  Generate and apply the manifests to your Kubernetes cluster using Kustomize:

```bash
kubectl apply -k deployments/overlays/development
```

After deployment, once the service is available, access it via your browser. Depending on your Service type, additional Ingress configuration might be required.

## Development

Instructions for local development using Go.

1.  **Get Dependencies:**
    ```bash
    go mod tidy
    ```
2.  **Run Locally:**
    Set the necessary environment variables and start the application:
    ```bash
    export OIDC_ISSUER_URL="https://accounts.google.com"
    export OIDC_CLIENT_ID="YOUR_LOCAL_CLIENT_ID"
    export OIDC_CLIENT_SECRET="YOUR_LOCAL_CLIENT_SECRET"
    export OIDC_REDIRECT_URL="http://localhost:8080/callback"
    go run cmd/serve/main.go
    ```
    Access `http://localhost:8080` in your browser.

## License

[MIT LICENSE](LICENSE)
