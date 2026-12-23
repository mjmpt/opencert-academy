---
id: cdl-l-1.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-1.2]
lang: pt-br
title: "Modelos de nuvem e modelos de serviço: nuvem privada, híbrida, multicloud, IaaS, PaaS e SaaS"
summary: "Quando uma organização escolhe nuvem privada, nuvem híbrida ou multicloud, e como IaaS, PaaS e SaaS dividem o trabalho entre cliente e provedor."
origin: ai-draft
sources:
  - url: https://cloud.google.com/learn/what-is-hybrid-cloud
    title: "What is hybrid cloud? (Google Cloud)"
    checked: 2026-11-24
    expect: ["hybrid cloud"]
  - url: https://cloud.google.com/learn/what-is-multicloud
    title: "What is multicloud? (Google Cloud)"
    checked: 2026-11-24
    expect: ["multicloud"]
  - url: https://cloud.google.com/learn/paas-vs-iaas-vs-saas
    title: "PaaS vs IaaS vs SaaS vs CaaS (Google Cloud)"
    checked: 2026-11-24
    expect: ["Infrastructure as a service", "Platform as a service", "Software as a service"]
  - url: https://cloud.google.com/learn/what-is-cloud-computing
    title: "What is cloud computing? (Google Cloud)"
    checked: 2026-11-24
    expect: ["cloud computing"]
  - url: https://cloud.google.com/network-connectivity/docs/interconnect/concepts/overview
    title: "Cloud Interconnect overview (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["Encrypt Cloud Interconnect traffic", "HA VPN over Cloud Interconnect"]
  - url: https://cloud.google.com/sdk/gcloud/reference/compute/instances/describe
    title: "gcloud compute instances describe (Google Cloud CLI)"
    checked: 2026-12-23
    expect: ["describe a virtual machine instance"]
  - url: https://cloud.google.com/sdk/gcloud/reference/run/services/describe
    title: "gcloud run services describe (Google Cloud CLI)"
    checked: 2026-12-23
    expect: ["omitting metadata specific to this deployment and status info"]
  - url: https://cloud.google.com/run/docs/reference/rest/v1/namespaces.services
    title: "Cloud Run v1 Service resource (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["latestReadyRevisionName"]
  - url: https://cloud.google.com/run/docs/managing/revisions
    title: "Manage Cloud Run revisions (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["immutable revision"]
  - url: https://cloud.google.com/run/docs/overview/what-is-cloud-run
    title: "Cloud Run overview (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["fully managed application platform"]
  - url: https://cloud.google.com/compute/docs/reference/rest/v1/instances
    title: "Compute Engine v1 Instance resource (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["disks[].boot"]
  - url: https://cloud.google.com/run/docs/logging
    title: "Logging and viewing logs in Cloud Run (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["Logs Explorer", "Cloud Run Revision"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Três restrições de implantação em um grupo hospitalar
Um grupo hospitalar enfrenta três realidades simultâneas: seu prontuário eletrônico (EHR) deve permanecer no datacenter local até o fim de uma revisão regulatória; o time de analytics quer consultar coortes anonimizadas no BigQuery e em modelos de IA do Google Cloud; e uma rede de clínicas recém-adquirida roda tudo em outro provedor de nuvem pública. O CIO pede: "Defina qual modelo de nuvem descreve nosso cenário e escolha o modelo de serviço ideal para cada sistema".
:::

## Modelos de implantação: onde as cargas de trabalho vivem

Dois eixos separados classificam a arquitetura em nuvem com clareza. **Modelos de implantação** indicam *onde* a infraestrutura roda e quem a compartilha; **modelos de serviço** indicam *quanto* da pilha de hardware e software o provedor opera por você.

- **Nuvem privada (private cloud)**: infraestrutura dedicada a uma única organização, executada localmente ou hospedada por um parceiro. Oferece automação, autosserviço e controle máximo, porém você mantém investimento de capital em hardware, planejamento de capacidade e rotina de patches.
- **Nuvem híbrida (hybrid cloud)**: combina ambientes locais ou nuvem privada com uma **nuvem pública**, para que as cargas usem serviços dos dois ambientes. O hospital que mantém prontuários locais e analisa cópias no Google Cloud opera um cenário **híbrido** clássico.
- **Multicloud**: consome serviços de **dois ou mais provedores de nuvem pública** simultaneamente. Empresas adotam multicloud para escolher os melhores recursos de cada provedor, cumprir regulações regionais, evitar dependência exclusiva ou integrar aquisições.

| Modelo | Onde as cargas rodam | Motivador típico de negócio | Principal compromisso |
|---|---|---|---|
| Nuvem privada | Dedicada a uma organização | Conformidade rígida, legado acoplado, carga estável | Capacidade, custo e manutenção ficam internos |
| Nuvem híbrida | Local mais nuvem pública conectada | Migração gradual, residência local, picos | Dois ambientes para proteger, monitorar e ligar |
| Multicloud | Dois ou mais provedores públicos | Melhores ferramentas, fusões, resiliência | Mais habilidades e governança multinuvem |

Híbrido e multicloud **não são excludentes**. Grandes empresas reguladas costumam operar ambos ao mesmo tempo, usando padrões como imagens de contêiner OCI e ferramentas como Kubernetes para melhorar a portabilidade.

## Modelos de serviço: equilibrando controle e esforço operacional

- **Infrastructure as a Service (IaaS)**: o Google gerencia instalações físicas, rede, storage, servidores e virtualização. Você gerencia sistema operacional convidado, patches, runtime, aplicação e dados (VMs do **Compute Engine**). Ideal para máximo controle de SO ou software legado certificado em kernels específicos.
- **Platform as a Service (PaaS)**: O Google gerencia a plataforma e a escala. A equipe fornece o código ou uma imagem de contêiner e configura o serviço, por exemplo, no **Cloud Run** ou no **App Engine**. Quem fornece uma imagem própria mantém as dependências dessa imagem.
- **Software as a Service (SaaS)**: o Google entrega uma aplicação pronta no navegador (**Google Workspace**, **Looker**). Você gerencia usuários, permissões e dados de negócio, eliminando quase todo o esforço de infraestrutura.

| Camada | Local | IaaS | PaaS | SaaS |
|---|---|---|---|---|
| Dados e acesso de usuários | Cliente | Cliente | Cliente | Cliente |
| Código da aplicação | Cliente | Cliente | Cliente | Provedor |
| Runtime e patches de SO | Cliente | Cliente | Provedor | Provedor |
| Virtualização e servidores | Cliente | Provedor | Provedor | Provedor |
| Datacenter físico e energia | Cliente | Provedor | Provedor | Provedor |

## Inspecionar uma VM do Compute Engine e um serviço do Cloud Run

Duas equipes dividem a responsabilidade pelos sistemas do hospital. A infraestrutura precisa identificar o disco de inicialização da VM de radiologia antes de atualizar o sistema operacional convidado. A equipe de aplicações acabou de implantar uma API de encaminhamentos no Cloud Run e precisa confirmar qual revisão atende às solicitações. Registre as duas constatações no chamado de mudança.

O terminal usa os comandos do Google para [descrever uma instância do Compute Engine](https://cloud.google.com/sdk/gcloud/reference/compute/instances/describe#EXAMPLES) e [inspecionar um serviço do Cloud Run](https://cloud.google.com/sdk/gcloud/reference/run/services/describe#EXAMPLES). Os nomes, a imagem e as saídas são simulados. A VM fica na zona `us-central1-a` e o serviço Cloud Run na região `us-central1`. Use **Hint** para ver o comando completo com o projeto e a localização de cada tarefa.

```oca-lab
{
  "id": "cdl-l-1-2-gcloud-service-responsibility",
  "type": "terminal",
  "title": "Identifique o disco de inicialização e a revisão do Cloud Run que atende o tráfego",
  "prompt": "Inspecione a VM de radiologia, exporte a configuração da API e verifique qual revisão recebe o tráfego.",
  "promptText": "cloud-review$",
  "hostTitle": "Google Cloud CLI",
  "envBadge": "Simulation",
  "welcome": "Simulação do Google Cloud CLI. A saída é resumida. Os comandos são somente leitura.",
  "helpText": "Use Hint para ver o comando documentado da tarefa atual. Execute o comando neste terminal para examinar o recurso simulado.",
  "trademark": "Google Cloud, Compute Engine e Cloud Run são marcas registradas do Google LLC. A OpenCert Academy é independente.",
  "commands": {
    "gcloud compute instances describe radiology-viewer --project=oca-hospital-review --zone=us-central1-a --format=yaml": "disks:\n- boot: true\n  deviceName: radiology-viewer\n  mode: READ_WRITE\n  source: https://www.googleapis.com/compute/v1/projects/oca-hospital-review/zones/us-central1-a/disks/radiology-viewer\n  type: PERSISTENT\nname: radiology-viewer\nstatus: RUNNING",
    "gcloud run services describe referrals-api --project=oca-hospital-review --region=us-central1 --format=export": "apiVersion: serving.knative.dev/v1\nkind: Service\nmetadata:\n  name: referrals-api\nspec:\n  template:\n    spec:\n      containers:\n      - image: us-central1-docker.pkg.dev/oca-hospital-review/apps/referrals-api:2026-12-23\n  traffic:\n  - latestRevision: true\n    percent: 100",
    "gcloud run services describe referrals-api --project=oca-hospital-review --region=us-central1 --format=yaml": "apiVersion: serving.knative.dev/v1\nkind: Service\nmetadata:\n  name: referrals-api\nspec:\n  template:\n    spec:\n      containers:\n      - image: us-central1-docker.pkg.dev/oca-hospital-review/apps/referrals-api:2026-12-23\n  traffic:\n  - latestRevision: true\n    percent: 100\nstatus:\n  latestCreatedRevisionName: referrals-api-00007-j7m\n  latestReadyRevisionName: referrals-api-00006-z3t\n  traffic:\n  - percent: 100\n    revisionName: referrals-api-00006-z3t"
  },
  "tasks": [
    {
      "id": "identify-vm-boot-disk",
      "prompt": "Inspecione a VM em us-central1-a. Encontre o disco marcado com boot: true.",
      "hint": "gcloud compute instances describe radiology-viewer --project=oca-hospital-review --zone=us-central1-a --format=yaml",
      "accept": [
        "^gcloud\\s+compute\\s+instances\\s+describe\\s+radiology\\-viewer\\s+\\-\\-project=oca\\-hospital\\-review\\s+\\-\\-zone=us\\-central1\\-a\\s+\\-\\-format=yaml$"
      ],
      "success": "A VM radiology-viewer está em RUNNING. O disco persistente de mesmo nome é o de inicialização."
    },
    {
      "id": "export-service-config",
      "prompt": "Exporte a configuração do serviço Cloud Run em us-central1. Identifique a imagem configurada.",
      "hint": "gcloud run services describe referrals-api --project=oca-hospital-review --region=us-central1 --format=export",
      "accept": [
        "^gcloud\\s+run\\s+services\\s+describe\\s+referrals\\-api\\s+\\-\\-project=oca\\-hospital\\-review\\s+\\-\\-region=us\\-central1\\s+\\-\\-format=export$"
      ],
      "success": "A configuração especifica a imagem referrals-api no Artifact Registry."
    },
    {
      "id": "read-serving-revision",
      "prompt": "Consulte o estado do serviço Cloud Run. Compare a última revisão criada com a que recebe tráfego.",
      "hint": "gcloud run services describe referrals-api --project=oca-hospital-review --region=us-central1 --format=yaml",
      "accept": [
        "^gcloud\\s+run\\s+services\\s+describe\\s+referrals\\-api\\s+\\-\\-project=oca\\-hospital\\-review\\s+\\-\\-region=us\\-central1\\s+\\-\\-format=yaml$"
      ],
      "success": "A revisão 00007 é a última criada. A revisão 00006 está pronta e ainda recebe 100% do tráfego.",
      "diagnostics": [
        {
          "match": "^gcloud\\s+run\\s+services\\s+describe\\s+referrals\\-api\\s+\\-\\-project=oca\\-hospital\\-review\\s+\\-\\-region=us\\-central1\\s+\\-\\-format=export$",
          "why": "O formato export omite o estado do serviço. Use --format=yaml para consultar a revisão pronta e o tráfego."
        }
      ]
    }
  ]
}
```

### O que registrar no chamado de mudança

- **VM de radiologia.** O campo `disks[].boot` identifica o disco de inicialização. `status: RUNNING` confirma que a VM está ligada. Antes de marcar a manutenção, a equipe de infraestrutura verifica separadamente a versão do sistema convidado e os patches instalados.
- **Configuração da API.** O campo `spec.template.spec.containers[].image` mostra a imagem configurada. Anexe a exportação à revisão da mudança. A equipe de aplicações mantém as dependências da imagem atualizadas.
- **Tráfego da API.** O campo `status.latestCreatedRevisionName` identifica a revisão mais recente. `status.traffic` mostra que as solicitações ainda chegam à revisão anterior. No [Logs Explorer](https://cloud.google.com/run/docs/logging#viewing-logs-cloud-logging), selecione **Cloud Run Revision** e filtre por `referrals-api-00007-j7m`. Consulte os eventos da nova revisão antes de encerrar a mudança.

## Mapa das cargas do hospital e governança contínua

```text
Workload                     Deployment model   Service model          Rationale
---------------------------  -----------------  ---------------------  ---------------------------------------
Core EHR database            Private / on-prem  On-premises (retain)   Open regulatory review pending
Cohort research analytics    Hybrid             PaaS (BigQuery)        Query de-identified cloud copies
Clinic booking platform      Multicloud         SaaS (acquired vendor) Inherited during clinic acquisition
New patient web portal       Public cloud       PaaS (Cloud Run)       Equipe pequena precisa de escala gerenciada
Legacy radiology imaging     Public cloud       IaaS (Compute Engine)  Vendor certifies custom OS image only
Staff email and documents    Public cloud       SaaS (Workspace)       Commodity workload; zero server value
```

Em ambientes híbridos e multicloud, centralize **identidade (SSO/IAM)**, e planeje a conexão com a VPC. Cloud VPN criptografa o tráfego. Cloud Interconnect oferece conectividade privada e requer configuração separada de criptografia, por exemplo com HA VPN over Cloud Interconnect. Uma plataforma comum de contêineres e padrões de SQL facilitam a operação. Teste separadamente as redes e as regras de IAM de cada provedor. Revise escolhas de modelo anualmente conforme regulações evoluem.

## Quando escolher nuvem privada, híbrida ou multicloud na prática

Nenhuma arquitetura atende igualmente a todas as empresas. Antes de aprovar um novo projeto, avalie quatro critérios concretos junto com segurança, jurídico e finanças:

1. **Conformidade e residência de dados**: alguns setores (como saúde, finanças e governo) exigem manter registros identificáveis em território nacional ou em infraestrutura fisicamente isolada até que auditorias sejam concluídas. Nesses casos, a **nuvem híbrida** permite manter o núcleo regulado localmente enquanto cargas analíticas anonimizadas aproveitam a elasticidade da nuvem pública.
2. **Habilidades da equipe e velocidade de entrega**: times pequenos entregam mais valor em **PaaS** e **SaaS**, onde o Google Cloud absorve patches de sistema operacional, escalonamento automático e alta disponibilidade. Escolher **IaaS** por hábito consome horas valiosas em manutenção rotineira sem ganho real para o cliente.
3. **Estratégia contra dependência exclusiva**: empresas que adotam **multicloud** frequentemente usam padrões como OCI e SQL, além de ferramentas como Kubernetes e infraestrutura como código para equilibrar risco, atender clientes globais e integrar aquisições sem reescrever aplicações inteiras.
4. **Custo total de propriedade e operação contínua**: operar dois ou três ambientes ao mesmo tempo exige monitoramento unificado, governança de custos (FinOps), políticas de acesso consistentes e treinamentos contínuos. Sem essa disciplina, economias prometidas pela nuvem rapidamente se perdem em retrabalho e transferência excessiva de dados.

## Evoluindo gradualmente de IaaS para PaaS e SaaS

Uma migração madura raramente ocorre de uma só vez. No primeiro trimestre, o grupo hospitalar pode mover a aplicação legada de radiologia em modo **lift and shift** para **Compute Engine (IaaS)** apenas para desativar o datacenter antigo dentro do prazo contratual. Nos meses seguintes, novos módulos digitais (como portal de agendamento e notificações de exames) nascem diretamente em **Cloud Run (PaaS)** com implantação contínua e escala automática até zero durante a madrugada. Já serviços comoditizados como e-mail, planilhas e colaboração migram para **Google Workspace (SaaS)**, liberando administradores para focar em segurança, privacidade e interoperabilidade clínica.

Documente em cada revisão semestral o dono de cada sistema, o modelo de nuvem escolhido, os requisitos de conformidade e as oportunidades de subir na pilha para serviços mais gerenciados. Esse hábito mantém o portfólio enxuto, seguro e alinhado às metas de negócio.

## Perguntas-chave para revisões de arquitetura

Ao avaliar a migração de qualquer sistema existente, reúna engenharia, segurança e negócios para responder cinco perguntas objetivas antes de provisionar infraestrutura:

- O software exige acesso direto ao sistema operacional ou a kernels certificados pelo fabricante? Se não exigir, avalie **PaaS** antes de **IaaS**.
- Os dados podem residir fora do datacenter corporativo após anonimização ou criptografia? Isso define se a arquitetura será pública, híbrida ou privada.
- Existem contratos de aquisição ou requisitos regionais que já envolvem outro provedor público? Se sim, formalize padrões **multicloud** de identidade, rede e observabilidade.
- Qual é o custo mensal de manutenção humana (patches, backups, plantão) comparado ao uso de um serviço gerenciado?
- Como os usuários serão autenticados e como o acesso será revogado imediatamente em caso de desligamento?

Registrar essas respostas em um documento breve evita escolhas baseadas apenas em preferência técnica individual e cria histórico auditável para auditorias futuras.

:::predict Um gerente diz: "Usamos e-mail SaaS, então o Google Cloud responde se alguém compartilhar planilhas de pacientes publicamente". Isso está certo?
**Não.** Em **todos** os modelos (inclusive SaaS), **você** continua responsável por identidades, MFA, permissões de acesso, classificação e compartilhamento externo de dados.
:::

:::warning Não escolha IaaS por hábito nem confunda híbrido com multicloud
Equipes habituadas a datacenters frequentemente escolhem VMs quando **PaaS** (Cloud Run) remove patches e escala sozinho. Conectar seu datacenter a **uma** nuvem pública é **híbrido**, não multicloud.
:::

:::exam-lens O que o Cloud Digital Leader avalia em cdl-1.2
Diferencie **privado**, **híbrido** e **multicloud**. Associe sistemas a **IaaS**, **PaaS** e **SaaS** equilibrando **controle** e **esforço operacional**, lembrando que **dados e acesso pertencem sempre ao cliente**.
:::
