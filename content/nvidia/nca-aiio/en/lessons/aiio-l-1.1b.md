---
id: aiio-l-1.1b
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-1.1]
lang: en
title: "NVIDIA software stack: runtimes, containers, and compatibility"
summary: "Decide how host drivers, container images, and application runtimes must be paired so AI jobs start portably."
origin: ai-draft
sources:
  - url: https://www.nvidia.com/en-us/learn/certification/ai-infrastructure-operations-associate/
    title: "NVIDIA AI Infrastructure and Operations Associate certification (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "inference", "data center"]
  - url: https://kubernetes.io/docs/concepts/workloads/pods/
    title: "Pods (Kubernetes Documentation)"
    checked: 2026-12-09
    expect: ["kubernetes", "gpu", "memory"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A research team promotes a container image from a developer workstation to a shared cluster and the image starts, yet GPU calls inside it return no device found. The image worked locally because the workstation injected devices through a different runtime setting. The cluster team must explain driver compatibility, image contents, and the toolkit configuration that decides whether GPUs appear inside the container, then prove the fix with a short test job.
:::

## What you need to know

### Core ideas for this decision

**Driver compatibility model**: The host driver must be new enough for the CUDA release that the container expects, because the container brings user space libraries while the host supplies the kernel side. Compatibility is therefore a pairing decision, not a property of the image alone. Record host driver and image CUDA expectations together.

**Image contents versus host contents**: A training image typically contains the framework, Python packages, and CUDA user space libraries, but not the host kernel driver. Files copied into the running container do not change the host modules that actually drive the device. List what lives in the image and what lives on the host.

**Container toolkit injection**: The NVIDIA Container Toolkit discovers GPUs on the host and presents the selected devices and driver libraries inside the container. If the runtime is not configured, the container starts normally with no GPU visible, which makes this a silent configuration failure rather than a crash. Verify device visibility inside the container, not container startup alone.

| Object | Lives where | Changed by |
|---|---|---|
| Kernel driver | Host | Host package update |
| CUDA libraries | Image and host tools | Image build or host toolkit |
| Framework | Image | Image build |
| GPU devices | Host, injected | Toolkit and device plugin |
| Job request | Orchestrator | Pod or batch specification |

### How the pieces fit together

**Runtime selection in orchestrators**: Kubernetes device plugins and runtimes advertise GPU resources to the scheduler, so a job can request GPUs only when the node plugin is healthy. The application image, the runtime class, and the node plugin must all agree before allocation succeeds. Check node plugin health when pods stay pending.

**Version pinning and upgrades**: Pinning a known good driver, toolkit, and image combination prevents surprise breakage, and upgrades should be tested on one node before fleet rollout. A driver upgrade is a host change that affects every container on the node at once. Upgrade one node, run a test job, then roll forward.

## How it works in practice

Prove visibility at each layer in order: host device list, container device list, then scheduler view of the node. Stop at the first layer that disagrees.

```bash
nvidia-smi -L
docker run --rm --gpus all ubuntu nvidia-smi -L 2>/dev/null || echo no-docker-gpu-path
kubectl describe node node-01 | grep -i -A2 gpu || true
kubectl get pods -n training | head -n 20
```

If the host list works and the container list is empty, the fault sits in runtime injection rather than in the driver or the image code. If both lists work but the scheduler shows no GPU capacity, the device plugin or node labelling is the layer to repair. A local workstation success proves only the workstation pairing, because its runtime may inject devices by default while the cluster requires explicit configuration. The ticket should therefore record three separate results instead of one claim that GPUs are broken. That split lets the image owner, the platform owner, and the scheduler owner each fix the layer they own without rebuilding the others.

:::warning Common pitfalls
- **Declaring the image broken from one environment.** The same image can succeed locally and fail on a cluster with different injection settings.
- **Testing only container startup.** A container can start with no GPU and fail later inside the application.
- **Upgrading the fleet driver at once.** A host driver change affects every running container on each node.
- **Ignoring the device plugin.** Scheduler pending states often mean the plugin never advertised the GPU.
- **Copying libraries into a running container as a fix.** That hides the pairing fault and disappears on reschedule.
:::

:::exam-lens Exam focus
Read a pod ticket in three stages. The node advertises capacity, the scheduler places a workload with a resource request, and the process uses the assigned device. A successful scheduling event answers only the placement question. Check the workload specification and the application result separately.
:::

### Incident evidence: startup is not device access

In the cluster ticket, the pod reaches Running, its application reports no visible device, and the node advertises an allocatable GPU resource. A second pod on another node can run a short GPU check. Those observations distinguish scheduling from runtime injection. A Running pod only means the container process started. The advertised resource makes a total device plugin outage less likely, while the successful peer suggests the image can use a GPU somewhere. It does not prove the affected pod requested the resource or selected the expected runtime configuration.

Inspect the rendered pod specification and events for the resource request, node placement, and any runtime class. Compare those fields with the working pod without changing either workload. On the selected node, review device plugin and container runtime health using the platform’s supported status views. Inside the affected container, capture the device visibility check and application log. If the pod has no GPU resource request, correct the workload specification through its owning deployment process. If it requests a GPU but the node plugin is unhealthy, repair that node service under the cluster change procedure. If both are healthy and a peer pod works, compare runtime class and image digest before blaming the host driver.

A useful acceptance check is a short, approved test pod that requests one GPU, lands on the intended node pool, and reports a device from inside the container. Delete or allow the test pod to finish according to local policy, then verify the production workload through its normal rollout mechanism. Do not install a second driver inside the image. The host supplies the kernel driver, while the image supplies application libraries. Mixing those responsibilities can create a state that appears to work until the next node update.

```oca-lab
{
  "id": "aiio-l-1.1b-branch-ops",
  "type": "branch",
  "title": "Restore GPU access for a pod",
  "prompt": "Diagnose an inference worker after a deployment change.",
  "start": "inspect",
  "nodes": {
    "inspect": {
      "prompt": "A replacement pod starts on a GPU node but reports zero devices. Its rendered manifest lacks the GPU resource limit present in the last working revision. A separate GPU test pod succeeds. What should the deployment owner do?",
      "choices": [
        {
          "label": "Restore the approved GPU limit in the workload template and roll out one test replica.",
          "verdict": "best",
          "outcome": "The test replica requests the same device capacity as the working revision.",
          "explain": "The missing limit explains why placement on a GPU node alone did not secure access. The working test pod makes a node-wide fault less likely.",
          "next": "verify"
        },
        {
          "label": "Replace the node driver, application libraries and container runtime together.",
          "verdict": "avoid",
          "outcome": "The change affects other workloads and leaves the resource declaration unresolved.",
          "explain": "Changing host driver, image libraries, and runtime settings together would make the next pod result impossible to attribute."
        }
      ]
    },
    "verify": {
      "prompt": "The replacement worker now reaches Running with the intended limit. What evidence should accompany the rollout record?",
      "choices": [
        {
          "label": "Close the ticket when the replacement pod enters Running.",
          "verdict": "avoid",
          "outcome": "The original symptom could still occur in a running pod.",
          "explain": "A successful pod start does not prove that the requested GPU became visible to the application."
        },
        {
          "label": "Check the allocated device and run a small inference request through the worker on that GPU.",
          "verdict": "best",
          "outcome": "The test records both device visibility and a completed inference.",
          "explain": "The same pod evidence and a short GPU workload check establish both allocation and application access."
        }
      ]
    }
  }
}
```

:::predict A Kubernetes pod is Running but its application reports no GPU. The pod specification requests no GPU resource, the node advertises one allocatable GPU, and another pod with an explicit GPU request succeeds on that node. What is the next administrative correction?
Update the workload specification through its deployment owner to request the required GPU resource, then verify allocation and device visibility from inside a controlled test pod. The evidence points to a missing workload request, not a failed driver or a cluster wide device plugin outage.
:::

## Summary

- Driver compatibility model: Record host driver and image CUDA expectations together.
- Image contents versus host contents: List what lives in the image and what lives on the host.
- Container toolkit injection: Verify device visibility inside the container, not container startup alone.
- Runtime selection in orchestrators: Check node plugin health when pods stay pending.
- Version pinning and upgrades: Upgrade one node, run a test job, then roll forward.
