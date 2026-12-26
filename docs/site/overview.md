---
sidebar_position: 1
---

# HashiCorp Vault Connector

The HashiCorp Vault Connector connects the platform to one or more [HashiCorp Vault](https://www.vaultproject.io/) servers. It manages certificates of the PKI secrets engine and secrets in the KV secrets engine.

You can use it for certificates, for secrets, or for both.

## What you can do

| Function | Details |
|---|---|
| Issue, renew and revoke certificates | From a PKCS#10 request, with a role of a PKI secrets engine |
| Discover certificates | All certificates that the PKI secrets engines have stored |
| Create, read, update and delete secrets | In KV secrets engines of version 1 and 2 |

## How it works

The platform and Vault use different words for similar things:

| In the platform | In HashiCorp Vault |
|---|---|
| `Authority` | A Vault server and a login to it, for certificates |
| `RA Profile` | One PKI secrets engine and one of its roles |
| `Vault` | A Vault server and a login to it, for secrets |
| `Vault Profile` | One KV secrets engine and a path in it |
| `Secret` | One entry in this KV secrets engine |

The connector logs in to Vault for each operation, with one of three [authentication methods](prepare-vault/authentication.md): AppRole, Kubernetes or JWT/OIDC. It can do only what the policies of this login allow.

## Two registrations

The connector serves two versions of the connector interface, and the platform registers each of them as its own connector:

| Purpose | Version | Provider interfaces |
|---|---|---|
| Secrets | v2 | [Secret Provider](https://docs.otilm.com/docs/certificate-key/connectors/provider-interfaces/secret-provider) |
| Certificates | v1 | [Authority Provider](https://docs.otilm.com/docs/certificate-key/connectors/provider-interfaces/authority-provider-v2) and [Discovery Provider](https://docs.otilm.com/docs/certificate-key/connectors/provider-interfaces/discovery-provider), kind `HVault` |

Both use the same URL. Register only what you need.

## What it does not do

- It does not generate keys. Issuing and renewing a certificate need a certificate request.
- It does not pass the revocation reason on. Vault revokes the certificate without it.
- It does not discover certificates of roles that have [`no_store`](prepare-vault/pki.md#store-the-certificates) turned on, because Vault does not keep them.
- It does not discover secrets, and does not rotate them.
- It does not support Vault namespaces for certificates, only for secrets.

## Supported versions

HashiCorp Vault 1.14.0 or later.

## Where to start

1. [Prepare the database](deployment/index.md), and deploy the connector.
2. Prepare Vault for [certificates](prepare-vault/pki.md) or for [secrets](prepare-vault/kv.md), and [set up a login](prepare-vault/authentication.md).
3. [Manage certificates](integration-guide/certificates.md) or [manage secrets](integration-guide/secrets.md) in the platform.
