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

The connector does not authenticate its callers. Anyone who reaches it can use its login to Vault to issue certificates, so admit only ILM Core. The network plugin of the cluster must enforce NetworkPolicies.

Add this to `values.yaml`. The example fits a platform that its Helm chart installed in the same namespace:

```yaml
networkPolicy:
  enabled: true
  ingress:
    - podSelector:
        matchLabels:
          app.kubernetes.io/name: platform-core
    - podSelector:
        matchLabels:
          app.kubernetes.io/component: test-connection
```

The second entry admits the pod that `helm test` starts. If you leave out `ingress`, the policy admits all pods in the namespace.

If the Kubernetes Operator installed the platform, the label of ILM Core is `app.kubernetes.io/name: core`. Check the labels of your Core pods:

```bash
kubectl -n ilm get pods --show-labels
```

If ILM Core or Prometheus runs in another namespace, name the namespace and the pods in one entry. An entry with only a `namespaceSelector` admits every pod of that namespace:

```yaml
    - namespaceSelector:
        matchLabels:
          kubernetes.io/metadata.name: <NAMESPACE>
      podSelector:
        matchLabels:
          app.kubernetes.io/name: platform-core
```

### Replace your own NetworkPolicy

If you already created a NetworkPolicy with the name `hashicorp-vault-connector`, an upgrade with `networkPolicy.enabled: true` fails, because Helm does not take over an object that it did not create. Keep your policy and leave `networkPolicy` out of `values.yaml`, or replace it without a gap in the protection:

1. In the file of your policy, change `metadata.name` to `hashicorp-vault-connector-old`, and apply the file with `kubectl apply -f networkpolicy.yaml`.
2. Delete the policy with the old name:

   ```bash
   kubectl -n ilm delete networkpolicy hashicorp-vault-connector
   ```

3. Run the command of step 3 below, with `helm upgrade` instead of `helm install`.
4. Delete the renamed policy. Until then, both policies apply, and the connector admits what either of them admits:

   ```bash
   kubectl -n ilm delete networkpolicy hashicorp-vault-connector-old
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

### By hand

1. In the platform, open **Connectors** and create a connector.
2. Enter the URL `http://hashicorp-vault-connector-service.ilm.svc.cluster.local:8080`, keep the authentication type `None`, and click **Connect**.
3. Select the tab **v2** for secrets, or **v1** for certificates.
4. Enter a name, and create the connector. This documentation uses `HashiCorp-Vault-Connector-v2` for v2 and `HashiCorp-Vault-Connector` for v1.

For the other version, repeat these steps with the same URL.

### With the chart

The chart can send the registrations with each installation and upgrade, unless the number of replicas is 0. Add them to `values.yaml`, and keep only the versions you need:

```yaml
registration:
  platformUrl: http://core-service.ilm.svc.cluster.local:8080/api
  versions:
    - version: v1
      name: HashiCorp-Vault-Connector
    - version: v2
      name: HashiCorp-Vault-Connector-v2
```

`platformUrl` is the address of ILM Core with `/api` at the end. If the Kubernetes Operator installed the platform, use the service `core` instead of `core-service`.

1. Run the command of step 3 again, with `helm upgrade` instead of `helm install`.
2. Check the result. A failed registration does not make the upgrade fail, and Helm does not wait for it. A job tries for up to four minutes and writes the result to its log, which is empty until then:

   ```bash
   kubectl -n ilm logs --follow --tail=-1 \
     -l app.kubernetes.io/component=registration,otilm.com/connector=hashicorp-vault-connector
   ```

   The log is available until the next upgrade. It says `Registered` or `Not registered` for each version, with the reason below. `Already registered` means that the platform already has a connector with this name, or with this URL and version.
3. In the platform, open **Connectors** and approve the new connectors.

A later change of a name or of the URL does not change a connector that is already registered.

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

If the CA certificate is already in a Secret of your own in the namespace, name the Secret instead. It cannot be the Secret `trusted-certificates-hashicorp-vault-connector`, which belongs to the chart:

```yaml
trusted:
  existingSecret:
    name: vault-ca
    key: ca.crt
```

After you change this Secret, restart the pod yourself, as described below.

## Change other values

The [configuration reference](configuration.md) lists the settings of the connector. All values of the chart, with their descriptions:

```bash
helm show values oci://hub.omnitrustregistry.com/ilm-helm/hashicorp-vault-connector --version <VERSION>
```

Apply a change with `helm upgrade` and the same options as in step 3. After you change a Secret that you created, restart the pod yourself:

```bash
kubectl -n ilm rollout restart deployment hashicorp-vault-connector-deployment
```

## Remove the connector

```bash
helm uninstall hashicorp-vault-connector --namespace ilm
```

Nothing changes in HashiCorp Vault. The database, your Secret and the registrations in the platform remain. Remove the registrations in the platform by hand.
