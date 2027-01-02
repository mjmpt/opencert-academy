---
id: cplus-l-5.4
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-5.4]
lang: en
title: "What each DevOps tool is for"
summary: "Maps Ansible, Docker, the ELK stack, Git, GitHub Actions, Grafana, Jenkins, Kubernetes and Terraform to the job each tool performs and the output it leaves behind."
origin: ai-draft
sources:
  - url: https://docs.ansible.com/ansible/latest/getting_started/introduction.html
    title: "Ansible introduction (Ansible)"
    checked: 2027-01-02
    expect:
      - "idempotence and predictability when the system is in the state your playbook describes, ansible does not change anything, even if the playbook runs multiple times."
      - "you declare the desired state of a local or remote system in your playbook."
  - url: https://docs.opensearch.org/latest/
    title: "OpenSearch documentation (OpenSearch)"
    checked: 2027-01-02
    expect:
      - "documentation → opensearch dashboards explore and visualize your data using interactive dashboards."
      - "get started opensearch and opensearch dashboards all documentation build your opensearch solution using core tooling and visualizations."
  - url: https://developer.hashicorp.com/terraform/docs
    title: "Terraform documentation (HashiCorp)"
    checked: 2027-01-02
    expect:
      - "terraform cli use the terraform cli to manage configuration, plugins, infrastructure, and state."
      - "use cases popular use cases and related documentation you can use to create terraform configurations and workflows."
  - url: https://www.jenkins.io/doc/
    title: "Jenkins documentation (Jenkins)"
    checked: 2027-01-02
    expect:
      - "jenkins is a highly extensible product whose functionality can be extended through the installation of plugins."
  - url: https://git-scm.com/book/en/v2/Getting-Started-What-is-Git%3F
    title: "What is Git (Git SCM)"
    checked: 2027-01-02
    expect:
      - "a series of snapshots of a miniature filesystem"
  - url: https://docs.github.com/en/actions/get-started/understand-github-actions
    title: "Understanding GitHub Actions (GitHub Docs)"
    checked: 2027-01-02
    expect:
      - "continuous integration and continuous delivery (ci/cd) platform"
      - "a workflow is a configurable automated process"
  - url: https://docs.docker.com/learn/content/what-is-a-container/
    title: "What is a container? (Docker Docs)"
    checked: 2027-01-02
    expect:
      - "a container is an ordinary process on your computer"
      - "a registry, a repository, and a tag"
  - url: https://kubernetes.io/docs/concepts/overview/what-is-kubernetes/
    title: "Overview (Kubernetes)"
    checked: 2027-01-02
    expect:
      - "platform for managing containerized workloads and services"
      - "takes care of scaling and failover"
  - url: https://grafana.com/docs/grafana/latest/introduction/
    title: "About Grafana (Grafana)"
    checked: 2027-01-02
    expect:
      - "query, visualize, alert on, and explore your metrics, logs, and traces"
      - "wherever they are stored"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Harlan Water Authority tool handover

Harlan Water Authority runs its customer billing portal with nine tools listed in a spreadsheet: Git, Jenkins, Ansible, Terraform, Docker, Kubernetes, an ELK stack, Grafana, and GitHub Actions for one small service. The outgoing platform lead is leaving in two weeks. The incoming manager asks a fair question for each line: what does this tool decide, what does it change, and what breaks if we remove it? Nobody on the team can answer for three of the nine. The handover document has to map every tool to the job it owns before the lead's last day.

:::

## Version control and automation servers: Git and Jenkins

Git is the record of what changed. It stores snapshots of the repository with a parent pointer, an author, a message, and a timestamp, and branches are pointers that let work happen away from the main line. For the water authority, Git holds the billing application source, the pipeline definitions, and the configuration files that other tools read. Removing Git would not stop the portal, but it would remove the history and the review trail that every other tool assumes.

Jenkins is an automation server. It runs pipeline jobs that check out code, build it, run tests, and publish results. Its plugin system makes it extensible, and each installed plugin adds another component to maintain and update. Teams choose whether that flexibility and their existing integrations justify operating Jenkins themselves.

GitHub Actions is a CI/CD platform for automating repository workflows. A workflow is defined in YAML and can run for events such as a push or pull request, on a schedule, or manually. Jobs run on GitHub-hosted or self-hosted runners. It can cover the same build and test work as Jenkins, but it is not simply a hosted version of Jenkins. A team may use both: Jenkins for a legacy pipeline inside the datacenter and GitHub Actions for a newer service, as in the water authority's example.

## Configuration management with Ansible

Ansible configures machines that already exist. A playbook states what a host should look like, and Ansible works through the listed tasks to bring that host to the described condition. The property that makes it safe to run on a schedule is idempotence: when a host already matches the playbook, Ansible makes no changes, even on a second run.

```yaml
- name: Ensure billing agent is running
  hosts: billing_servers
  tasks:
    - name: Install the agent package
      ansible.builtin.package:
        name: billing-agent
        state: present
    - name: Start and enable the service
      ansible.builtin.service:
        name: billing-agent
        state: started
        enabled: true
```

Read the playbook as a statement of state, not a script of commands. The first task says the package must be present; if it already is, nothing happens. The second says the service must be running and enabled at boot. Ansible is the right tool for operating system settings, packages, service states, users, and files on hosts that already exist, including virtual machines and cloud instances created by another tool.

## Infrastructure as code with Terraform

Terraform creates and changes the infrastructure itself. Configuration files describe resources, the Terraform CLI manages configuration, plugins, infrastructure, and state, and the state file binds each declared resource to the real object in the provider. That binding is what lets Terraform compare the declared configuration with reality and show a plan before applying it.

```hcl
resource "aws_vpc" "billing" {
  cidr_block = "10.40.0.0/16"
}

resource "aws_subnet" "private" {
  vpc_id     = aws_vpc.billing.id
  cidr_block = "10.40.10.0/24"
}
```

The division of labor between the two tools is the point. Terraform decides that a network, subnet, and database exist and records their identifiers in state. Ansible decides what runs inside the server after it exists. A team that tries to create cloud networks with Ansible ends up reinventing state tracking, and a team that tries to manage package versions inside a running server with Terraform fights the resource model.

## Containers and orchestration: Docker and Kubernetes

Docker packages an application with its dependencies into an image and runs that image as a container. A Dockerfile describes the image build, a registry stores the resulting images, and a container is a running instance of one image. For the water authority the billing application image is the unit that moves from the build pipeline to the test environment and then to production.

Kubernetes runs containers across a cluster of machines. It schedules containers onto nodes, restarts them when they fail, exposes them through services with stable names, and rolls out new versions gradually. Its interface is declarative: the operator writes the desired object to the API and the cluster works to match it. Docker builds and runs one container on one host well. Kubernetes answers what happens when there are many containers, many hosts, and a requirement that a failed one is replaced without a person watching.

## Logs, metrics and dashboards: the ELK stack and Grafana

The ELK stack is the log side of observability. Elasticsearch stores and indexes log records so they can be searched, Logstash collects and parses them on the way in, and Kibana draws the dashboards. OpenSearch and OpenSearch Dashboards fill the same role in many environments, and the OpenSearch documentation describes dashboards that explore and visualize data and tooling for building a search solution. For the water authority this stack answers questions about a single request: which error appeared, on which host, at what time.

Grafana is the dashboard layer for metrics and other time series. It queries data sources and draws panels, alerts, and shared views; it does not store the metrics itself, so retention and collection belong to whatever system holds the data. The distinction matters in an incident: Grafana shows that error rates rose at 14:05, and the log stack shows the messages that explain why.

## Mapping a tool to the job it owns

| Tool | Category | Job it owns | Output |
|---|---|---|---|
| Git | Version control | Records snapshots, branches and history of code and configuration | Repository history |
| GitHub Actions | CI/CD platform | Runs workflows for configured repository events, schedules, or manual dispatch using hosted or self-hosted runners | Build and test results |
| Jenkins | Automation server | Runs pipeline jobs with plugins for integrations | Build and test results |
| Ansible | Configuration management | Applies declared state to existing hosts | Configured hosts |
| Terraform | Infrastructure as code | Creates and changes cloud and on-prem resources from configuration files | Managed infrastructure and state |
| Docker | Container build and runtime | Builds and runs application images with their dependencies | Container images |
| Kubernetes | Orchestration | Schedules and scales containers across a cluster | Running workloads |
| ELK stack | Log storage and search | Collects, stores, searches and displays logs | Searchable log index |
| Grafana | Visualization | Queries data sources and draws dashboards and alerts | Dashboards |

A short decision rule keeps the table useful. Ask what the tool changes. Terraform changes infrastructure, Ansible changes hosts, Docker builds images, Kubernetes runs workloads, Jenkins and GitHub Actions run pipeline jobs, the ELK stack stores and searches logs, and Grafana draws pictures from data that lives elsewhere. Git records all of it.

:::exam-lens Naming the job behind each tool

Objective 5.4 tests whether you can name the job each tool performs, not match a product slogan. Ask what the tool changes. Terraform creates and changes infrastructure from configuration files and keeps state that binds them to real resources. Ansible applies a declared state to hosts that already exist, and changes nothing when a host already matches. Jenkins and GitHub Actions run pipeline jobs; Jenkins extends through plugins, while GitHub Actions defines workflows on hosted or self-hosted runners. Docker builds and runs images, Kubernetes schedules containers, the ELK stack stores and searches logs, and Grafana draws dashboards from data sources. The common wrong turn is swapping Terraform and Ansible, or answering that Grafana stores the metrics it displays.

:::
