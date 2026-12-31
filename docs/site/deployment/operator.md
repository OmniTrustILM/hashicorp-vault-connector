---
sidebar_position: 2
sidebar_label: Kubernetes Operator
---

# Deploy with the Kubernetes Operator

The Kubernetes Operator deploys the connector and registers it in the platform for secrets. First [prepare the database and the Secret](index.md).

## 1. Create the `Connector` resource

Save this as `hashicorp-vault-connector.yaml`:

```yaml
apiVersion: otilm.com/v1alpha1
kind: Connector
metadata:
  name: hashicorp-vault-connector
  namespace: ilm
spec:
  replicas: 1
  image:
    repository: hub.omnitrustregistry.com/ilm/hashicorp-vault-connector
    tag: "<VERSION>"
  service:
    port: 8080
  securityContext:
    runAsNonRoot: true
    readOnlyRootFilesystem: true
  env:
    - name: DATABASE_SSL_MODE
      value: "require"    # disable for a database without TLS
  secretRefs:
    - name: hashicorp-vault-connector-credentials
      type: env
      keys:
        - secretKey: database_host
          envVar: DATABASE_HOST
        - secretKey: database_port
          envVar: DATABASE_PORT
        - secretKey: database_name
          envVar: DATABASE_NAME
        - secretKey: database_user
          envVar: DATABASE_USER
        - secretKey: database_password
          envVar: DATABASE_PASSWORD
  probes:
    liveness:
      path: /v2/health/liveness
    readiness:
      path: /v2/health/readiness
    startup:
      path: /v2/health/liveness
      failureThreshold: 45
  metrics:
    enabled: true
    path: /v1/metrics
  registration:
    name: "HashiCorp-Vault-Connector-v2"
    platformUrl: "http://core.ilm.svc.cluster.local:8080/api"
    authType: none
```

Adjust these values:

| Value | What to set |
|---|---|
| `namespace` | The namespace of the connector, where the Secret is. The examples use the namespace of the platform, `ilm`. For another one, change it in all commands and in the URL of the connector too |
| `<VERSION>` | A [released version](https://github.com/OmniTrustILM/hashicorp-vault-connector/releases) of the connector, 1.3.0 or later |
| `platformUrl` | The API of the platform, with `/api` at the end. The example fits a platform that the operator runs in the namespace `ilm`. For another platform, use its public URL, such as `https://ilm.example.com/api`. If you need only certificates, remove `registration` |

The operator admits all pods in the namespace of the connector. If other workloads share this namespace, or the platform runs in another one, follow [Network access](#network-access) first.

Then apply the resource:

```bash
kubectl apply -f hashicorp-vault-connector.yaml
```

## 2. Check the deployment

```bash
kubectl -n ilm get connector hashicorp-vault-connector
```

Wait until `PHASE` is `Running` and `HEALTHY` is `True`. If the phase is `Failed` or the pod does not start, see [Troubleshooting](../troubleshooting.md).

In the platform, open **Connectors** and approve `HashiCorp-Vault-Connector-v2` if it waits for approval.

## 3. Register the connector for certificates

The operator registers only version 2 of the interface, which serves secrets. For certificates, register version 1 by hand:

1. In the platform, open **Connectors** and create a connector.
2. Enter the URL `http://hashicorp-vault-connector.ilm.svc.cluster.local:8080`, keep the authentication type `None`, and click **Connect**.
3. Select the tab **v1**.
4. Enter a name, for example `HashiCorp-Vault-Connector`, and create the connector.

Continue with [Prepare HashiCorp Vault](../prepare-vault/index.md).

## Trust a private CA

If the certificate of Vault comes from a private CA, store the CA certificate in a Secret:

```bash
kubectl -n ilm create secret generic vault-ca --from-file=vault-ca.crt
```

Add these entries to the lists of the resource, and apply it again:

```yaml
spec:
  secretRefs:
    - name: vault-ca
      type: volume
      mountPath: /opt/vault-ca
  env:
    - name: SSL_CERT_DIR
      value: "/etc/ssl/certs:/opt/vault-ca"
```

The connector trusts it in addition to the public CAs.

## Network access

The connector does not authenticate its callers, so anyone who reaches it can use its login to Vault to issue certificates. The operator creates a NetworkPolicy that admits all pods in the namespace of the connector, and the operator itself. If the platform runs in another namespace, also apply this policy:

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: hashicorp-vault-connector-platform    # the operator uses hashicorp-vault-connector
  namespace: ilm
spec:
  podSelector:
    matchLabels:
      app.kubernetes.io/name: hashicorp-vault-connector
  policyTypes: [Ingress]
  ingress:
    - from:
        - namespaceSelector:
            matchLabels:
              kubernetes.io/metadata.name: <PLATFORM_NAMESPACE>
          podSelector:
            matchLabels:
              app.kubernetes.io/name: core    # platform-core if Helm installed the platform
      ports:
        - port: 8080
```

If Prometheus runs in another namespace, also admit its pods with a policy of your own.

If other workloads share the namespace, set `spec.networkPolicy.enabled` to `false` and apply your own policy first. It must admit ILM Core and the operator. The pods of the operator have the label `app.kubernetes.io/name: ilm-operator`. If the operator runs in another namespace, also add a `namespaceSelector` for it.

## Change or remove the connector

Change the resource and apply it again. The [configuration reference](configuration.md) lists the settings, and [The Connector CR](https://docs.otilm.com/docs/certificate-key/installation-guide/deployment/deployment-operator/custom-resources/connector) describes all fields. The operator restarts the pod when the Secret changes.

When you delete the resource, nothing changes in HashiCorp Vault. The database, the Secret and the registrations in the platform remain. Remove the registrations in the platform by hand.
