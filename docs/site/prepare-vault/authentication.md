---
sidebar_position: 3
sidebar_label: Authentication
---

# Set up a login

Choose one of the three methods. The commands attach both policies of the previous pages; leave out the one that you do not use.

| Method | Use it when |
|---|---|
| [Kubernetes](#kubernetes) | Vault can reach the API of the cluster in which the connector runs. There is no password to store |
| [JWT/OIDC](#jwtoidc) | Vault cannot reach the API of the cluster, but knows the key that signs its tokens. There is no password to store |
| [AppRole](#approle) | The other two are not possible |

> **For secrets, start with Kubernetes or JWT/OIDC.** With AppRole, the platform reads the credentials from a `Secret` that it already manages. Your first `Vault` therefore needs another method, unless a different connector already manages secrets.

## The service account of the connector

With Kubernetes and JWT/OIDC, the connector logs in as its service account:

| Deployment | Service account |
|---|---|
| Helm | `hashicorp-vault-connector-sa` |
| Kubernetes Operator | `hashicorp-vault-connector` |

The examples use the service account of the Helm chart and the namespace `ilm`.

## Kubernetes

If Vault runs in the same cluster:

```bash
vault auth enable kubernetes
vault write auth/kubernetes/config \
  kubernetes_host="https://kubernetes.default.svc"
```

The service account of Vault needs the cluster role `system:auth-delegator`; the Helm chart of Vault grants it. If Vault runs outside the cluster, see the [documentation of the method](https://developer.hashicorp.com/vault/docs/auth/kubernetes).

Then create the role:

```bash
vault write auth/kubernetes/role/vault-connector-role \
  bound_service_account_names=hashicorp-vault-connector-sa \
  bound_service_account_namespaces=ilm \
  audience=https://kubernetes.default.svc.cluster.local \
  token_policies=ilm-pki,ilm-kv \
  token_ttl=10m
```

`audience` is the audience of the tokens in your cluster. To find it, see [Find the issuer and the audience](#find-the-issuer-and-the-audience).

## JWT/OIDC

Vault checks the token with the public key of the cluster. If Vault can reach the issuer of the tokens:

```bash
vault auth enable jwt
vault write auth/jwt/config \
  oidc_discovery_url="<ISSUER>"
```

`<ISSUER>` is the issuer of the tokens in your cluster. To find it, see [Find the issuer and the audience](#find-the-issuer-and-the-audience).

If the issuer is the API server of the cluster, such as `https://kubernetes.default.svc.cluster.local`, Vault must trust the CA of the cluster and read the keys without a login. Allow this access:

```bash
kubectl create clusterrolebinding oidc-reviewer \
  --clusterrole=system:service-account-issuer-discovery \
  --group=system:unauthenticated
```

Then add the CA. If Vault runs in the cluster, its pod has the file:

```bash
vault write auth/jwt/config \
  oidc_discovery_url="<ISSUER>" \
  oidc_discovery_ca_pem=@/var/run/secrets/kubernetes.io/serviceaccount/ca.crt
```

If you do not want this access, or Vault cannot reach the issuer, store the public key of the cluster in Vault with `jwt_validation_pubkeys`, as the [documentation of the method](https://developer.hashicorp.com/vault/docs/auth/jwt/oidc-providers/kubernetes) describes.

Then create the role:

```bash
vault write auth/jwt/role/vault-connector-role \
  role_type=jwt \
  user_claim=sub \
  bound_audiences=https://kubernetes.default.svc.cluster.local \
  bound_subject=system:serviceaccount:ilm:hashicorp-vault-connector-sa \
  token_policies=ilm-pki,ilm-kv \
  token_ttl=10m
```

## AppRole

```bash
vault auth enable approle
vault write auth/approle/role/ilm \
  token_policies=ilm-pki,ilm-kv \
  token_ttl=10m
```

Read the role ID and create a secret ID. You enter both in the platform:

```bash
vault read -field=role_id auth/approle/role/ilm/role-id
vault write -f -field=secret_id auth/approle/role/ilm/secret-id
```

The secret ID is a password. If you limit its lifetime with `secret_id_ttl`, enter a new one in the platform before it expires. For certificates, the connector stores it [without encryption in its database](../operations.md#protect-the-database).

## Another path

If you enable a method at another path than `kubernetes`, `jwt` or `approle`, enter this path as **Mount Path** in the `Authority`. For secrets, the default paths are required.

## Find the issuer and the audience

Create a token and read its content:

```bash
kubectl -n ilm create token hashicorp-vault-connector-sa | cut -d. -f2 | tr '_-' '/+' \
  | awk '{while (length($0) % 4) $0 = $0 "="; print}' | base64 -d
```

`iss` is the issuer, and `aud` is the audience.

Next, connect the platform for [certificates](../integration-guide/certificates.md) or for [secrets](../integration-guide/secrets.md).
