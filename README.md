# HashiCorp Vault Connector

HashiCorp Vault `Connector` is the implementation of the following `Function Groups` and `Kinds`:

| Function Group       | Kind     |
|----------------------|----------|
| `Authority Provider` | `HVault` |
| `Discovery Provider` | `HVault` |

It also implements the `Secret Provider` interface for the KV secrets engine. The platform uses it when the connector is registered as v2.

[Documentation](docs/site/overview.md): deployment, integration with HashiCorp Vault, operation and troubleshooting. To try the API without the platform, use the [Postman collection](docs/postman/README.md).

HashiCorp Vault `Connector` is the implementation of certificate management for HashiCorp Vault PKI secrets engine that is compatible with the v2 client operations interface.

HashiCorp Vault `Connector` allows you to perform the following operations:

`Authority Provider`
- Issue certificate
- Renew certificate
- Revoke certificate
- Identify certificate
- Download CA certificate
- Download CRL

`Discovery Provider`
- Discover certificates

`Secret Provider`
- Create, read, update and delete secrets

## Database requirements

HashiCorp Vault `Connector` requires the PostgreSQL database version 12+.

## Docker container

HashiCorp Vault `Connector` is provided as a Docker container. Use the `hub.omnitrustregistry.com/ilm/hashicorp-vault-connector:tagname` image to pull the required image from the repository. The [configuration reference](docs/site/deployment/configuration.md) lists its environment variables.

## Deployment

| Method | Files |
|---|---|
| Helm | [Chart](deploy/charts/hashicorp-vault-connector/README.md) and [guide](docs/site/deployment/helm.md) |
| Kubernetes Operator | [Manifest](deploy/operator/README.md) and [guide](docs/site/deployment/operator.md) |
