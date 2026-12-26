---
sidebar_position: 1
sidebar_label: Helm
---

# Deploy with Helm

First [prepare the database and the Secret](index.md).

## 1. Write the values

Save this as `values.yaml`:

```yaml
existingSecret: hashicorp-vault-connector-credentials
database:
  sslMode: require    # disable for a database without TLS
```

The address of the database comes from the Secret. The chart then ignores `database.host` and the values of PgBouncer.

## 2. Restrict network access

The connector does not authenticate its callers, and the chart creates no NetworkPolicy. Anyone who reaches the connector can use its login to Vault to issue certificates. Admit only ILM Core before you install it. The network plugin of the cluster must enforce NetworkPolicies.

This example fits a platform that its Helm chart installed in the same namespace:

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: hashicorp-vault-connector
  namespace: ilm
spec:
  podSelector:
    matchLabels:
      app.kubernetes.io/name: hashicorp-vault-connector
  policyTypes: [Ingress]
  ingress:
    - from:
        - podSelector:
            matchLabels:
              app.kubernetes.io/name: platform-core
        - podSelector:
            matchLabels:
              app.kubernetes.io/component: test-connection
      ports:
        - port: 8080
```

The second entry admits the pod that `helm test` starts. If Prometheus reads the metrics of the connector, add another entry that admits its pods. If the Kubernetes Operator installed the platform, the label of ILM Core is `app.kubernetes.io/name: core`. Check the labels of your Core pods:

```bash
kubectl -n ilm get pods --show-labels
```

Then save the policy as `networkpolicy.yaml` and apply it:

```bash
kubectl apply -f networkpolicy.yaml
```

## 3. Install the chart

Replace `<VERSION>` with a [released version](https://github.com/OmniTrustILM/hashicorp-vault-connector/releases) of the connector, 1.3.0 or later:

```bash
helm install hashicorp-vault-connector \
  oci://hub.omnitrustregistry.com/ilm-helm/hashicorp-vault-connector \
  --version <VERSION> --namespace ilm --values values.yaml --wait
```

## 4. Check the deployment

```bash
helm test hashicorp-vault-connector --namespace ilm
```

The phase of the test must be `Succeeded`. If the pod of the connector does not start, see [Troubleshooting](../troubleshooting.md).

## 5. Register the connector

The connector serves secrets and certificates through [two versions of the interface](../overview.md#two-registrations). Register one or both:

1. In the platform, open **Connectors** and create a connector.
2. Enter the URL `http://hashicorp-vault-connector-service.ilm.svc.cluster.local:8080`, keep the authentication type `None`, and click **Connect**.
3. Select the tab **v2** for secrets, or **v1** for certificates.
4. Enter a name, and create the connector. This documentation uses `HashiCorp-Vault-Connector-v2` for v2 and `HashiCorp-Vault-Connector` for v1.

For the other version, repeat these steps with the same URL.

Continue with [Prepare HashiCorp Vault](../prepare-vault/index.md).

## Trust a private CA

If the certificate of Vault comes from a private CA, add the CA certificate to `values.yaml`:

```yaml
trusted:
  certificates: |
    -----BEGIN CERTIFICATE-----
    ...
    -----END CERTIFICATE-----
```

The connector trusts it in addition to the public CAs. If you add several certificates, put them one after the other.

## Change other values

The [configuration reference](configuration.md) lists the settings of the connector. All values of the chart, with their descriptions:

```bash
helm show values oci://hub.omnitrustregistry.com/ilm-helm/hashicorp-vault-connector --version <VERSION>
```

Apply a change with `helm upgrade` and the same options as in step 3. After you change the Secret, restart the pod yourself:

```bash
kubectl -n ilm rollout restart deployment hashicorp-vault-connector-deployment
```

## Remove the connector

```bash
helm uninstall hashicorp-vault-connector --namespace ilm
```

Nothing changes in HashiCorp Vault. The database, your Secret, the NetworkPolicy and the registrations in the platform remain. Remove the registrations in the platform by hand.
