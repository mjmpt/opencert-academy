---
id: cka-l-1.6
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-1.6]
lang: en
title: "CustomResourceDefinitions: extending the API"
summary: "Declare custom resources with CustomResourceDefinitions and understand schema validation and versions."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/tasks/extend-kubernetes/custom-resources/custom-resource-definitions/
    title: "CustomResourceDefinitions (Kubernetes)"
    checked: 2026-12-11
    expect: ["CustomResourceDefinition"]
  - url: https://kubernetes.io/docs/concepts/extend-kubernetes/operator/
    title: "Operator pattern (Kubernetes)"
    checked: 2026-12-11
    expect: ["operator"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

The platform team needs an Application object describing a whole stack: deployment, service, configmap, and scaling rules in one declaration. Kubernetes core has no Application kind, so they define a CustomResourceDefinition, publish instances of it, and let a controller act on them. CRDs extend the API declaratively and are a named CKA competency.

## What you need to know

### CRDs register new kinds with the API server

A CustomResourceDefinition declares group, kind, plural name, scope (Namespaced or Cluster), and versions. Once applied, the API server accepts objects of that kind, lists them, watches them, and stores them in etcd like built-in types. kubectl feels native: kubectl get applications works immediately. The CRD is the schema contract; instances are data. Installing a CRD does not create behaviour by itself. Something must reconcile instances, usually an operator controller. This separation explains why CRDs appear in platform stacks alongside operators.

CRD equals API registration. Behaviour comes from a controller reading instances.

### Versions and schema keep instances honest

Each CRD lists served versions, one storage version, and optional OpenAPIV3 schema validation per version specifying required fields, types, enums, and numeric bounds. Structure schemas reject malformed instances at apply time. Multiple versions coexist during upgrades with conversion handled by the API server for structural schemas. The administrator versions the Application CRD as v1alpha1 for staging experiments and promotes v1beta1 storage after validation rules stabilise. Schema discipline prevents controllers from consuming garbage instances they cannot reconcile safely.

Schema validation at the API boundary protects downstream controllers.

### Scope decides where instances live

Namespaced CRDs create objects inside namespaces with RBAC and quota behaviour teams expect. Cluster scoped CRDs create cluster wide objects for platform level resources. Choosing scope is an API design decision with security consequences. Most application level CRDs are namespaced. Platform CRDs describing clusters or storage classes are cluster scoped. Exam tasks may ask to create a CRD with given group, version, kind, and scope, then create an instance and verify it with kubectl get. Field precision in the YAML is the graded skill.

Namespaced for application objects, cluster scoped for platform objects.

### Lifecycle is apply, validate, version, retire

CRDs install with kubectl apply like any manifest. Deleting a CRD deletes all its instances, a destructive consequence requiring respect in production. controller-gen and kubebuilder tooling generate CRDs from Go types in operator projects, but CKA candidates hand-write small CRDs correctly. The scenario team versions Application carefully and rehearses deletion in staging first. CRD literacy also explains operator installation steps, since operators ship CRDs plus RBAC plus controller deployment as one package.

Deleting a CRD deletes every instance. Rehearse retirement in staging.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the Application platform object, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the Application platform object as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Define an Application CRD, create instances, and validate schema behaviour.

1. Write the CRD with group, namespaced scope, and v1beta1 version.
2. Add OpenAPIV3 schema requiring image and replicas fields.
3. Apply the CRD and confirm kubectl api-resources lists the kind.
4. Create valid and invalid instances to observe schema rejection.
5. Verify instance fields with kubectl get and describe.

```yaml
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: applications.platform.example.com
spec:
  group: platform.example.com
  scope: Namespaced
  names:
    kind: Application
    plural: applications
  versions:
  - name: v1beta1
    served: true
    storage: true
    schema:
      openAPIV3Schema:
        type: object
        required: [spec]
        properties:
          spec:
            type: object
            required: [image, replicas]
            properties:
              image: {type: string}
              replicas: {type: integer, minimum: 1}
```

The CRD registers group platform.example.com with Namespaced scope and one served storage version. Schema requires spec.image and spec.replicas at apply time. Applying the definition makes Application a first class kubectl resource. Invalid instances fail validation immediately, protecting the controller that will reconcile them later.

| Field | Meaning | Exam trap |
|---|---|---|
| group | API group prefix | Must match plural suffix convention |
| scope | Namespaced or Cluster | Wrong scope breaks instance placement |
| versions[].storage | The stored version | Exactly one storage version per CRD |
| schema | Instance validation | Missing fields rejected at apply |

## Common pitfalls

- **Expecting behaviour from CRDs alone.** Controllers create behaviour. CRDs register types.
- **Deleting CRDs casually.** All instances vanish with the definition. Back up instances first.
- **Multiple storage versions.** Exactly one version stores data. Others convert.
- **Skipping schema validation.** Controllers choke on malformed instances. Validate at the API boundary.
- **Wrong scope choices.** Namespaced apps in cluster scope confuse RBAC design. Decide deliberately.

## Exam focus

- Declare CRDs with group, kind, scope, and versions.
- Validate instances with OpenAPIV3 structural schema.
- Create and inspect custom resource instances.
- Plan CRD versioning and retirement safely.

## Summary

- The application platform object comes first: read current cluster state before changing anything.
- **CRDs register new kinds with the API server**: A CustomResourceDefinition declares group, kind, plural name, scope (Namespaced or Cluster), and versions.
- **Versions and schema keep instances honest**: Each CRD lists served versions, one storage version, and optional OpenAPIV3 schema validation per version specifying required fields, types, enums, and numeric bounds.
- **Scope decides where instances live**: Namespaced CRDs create objects inside namespaces with RBAC and quota behaviour teams expect.
- **Lifecycle is apply, validate, version, retire**: CRDs install with kubectl apply like any manifest.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
