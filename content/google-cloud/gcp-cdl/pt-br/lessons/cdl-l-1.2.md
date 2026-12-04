---
id: cdl-l-1.2
exam: gcp-cdl
lang: pt-br
title: "Modelos de nuvem e modelos de serviço: nuvem privada, híbrida, multicloud, IaaS, PaaS e SaaS"
summary: "Quando uma organização escolhe nuvem privada, nuvem híbrida ou multicloud, e como IaaS, PaaS e SaaS dividem o trabalho entre cliente e provedor."
---

## Cenário

Um grupo hospitalar tem três problemas na mesa do diretor de TI. Primeiro, os prontuários dos pacientes precisam ficar no próprio datacenter por enquanto, porque uma análise do órgão regulador ainda está aberta. Segundo, a equipe de analytics quer usar o BigQuery e os modelos de IA do Google. Terceiro, o grupo acabou de comprar uma rede menor de clínicas que roda tudo em outro provedor de nuvem. Um chamado do CIO pergunta: "Qual modelo de nuvem estamos realmente usando, e qual modelo de serviço cada novo sistema deve usar?"

A resposta exige dois conjuntos de palavras. **Modelos de nuvem** (também chamados de modelos de implantação ou arquiteturas) descrevem *onde* as cargas de trabalho rodam. **Modelos de serviço** descrevem *quanto* da pilha o provedor gerencia.

## O que você precisa saber

### Nuvem privada

Uma **nuvem privada** é uma infraestrutura no estilo de nuvem usada por uma única organização. Ela pode rodar no datacenter da própria organização ou ser hospedada por um provedor. Oferece autoatendimento e automação, mas a organização fica com o planejamento de capacidade e, muitas vezes, com o hardware.

Casos de uso: exigências rígidas de regulação ou de residência de dados, cargas muito previsíveis, ou sistemas que ainda não podem ser movidos. A contrapartida é custo e velocidade: você ainda compra para o pico e não tem a variedade de serviços gerenciados do provedor.

### Nuvem híbrida

Uma **nuvem híbrida** combina infraestrutura local ou privada com nuvem pública e as conecta para que cargas e dados trabalhem juntos. Os prontuários do hospital ficam no local enquanto o analytics roda no Google Cloud. Isso é híbrido.

Benefícios: mudar no seu ritmo, manter sistemas sensíveis no local, usar a nuvem em picos e aplicar analytics e IA da nuvem a dados que estão em parte no local. A contrapartida é a complexidade: dois ambientes para proteger, conectar e operar.

### Multicloud

**Multicloud** significa usar serviços de mais de um provedor de nuvem pública. A rede de clínicas em outro provedor, somada aos projetos do grupo no Google Cloud, torna o hospital multicloud.

Motivos para escolher: usar o melhor serviço de cada provedor, atender necessidades regionais ou regulatórias, evitar dependência de um único fornecedor, ou simplesmente por causa de fusões e aquisições. A contrapartida, de novo, é a complexidade. Padrões abertos e ferramentas portáveis como o Kubernetes a reduzem.

| Modelo | Onde as cargas rodam | Motivo típico | Principal contrapartida |
|---|---|---|---|
| Nuvem privada | Dedicada a uma organização | Controle, regulação, carga previsível | Capacidade e custo de hardware continuam com você |
| Nuvem híbrida | Local mais nuvem pública, conectados | Mudança gradual, dados que precisam ficar no local | Dois ambientes para operar e conectar |
| Multicloud | Duas ou mais nuvens públicas | Melhor de cada um, aquisições, evitar dependência | Mais habilidades e ferramentas, governança mais difícil |

Híbrido e multicloud não se excluem. Muitas grandes organizações são as duas coisas.

### Os modelos de serviço

Os modelos de serviço descrevem quem gerencia cada camada da pilha: rede, armazenamento, servidores, virtualização, sistema operacional, runtime, dados e a própria aplicação.

- **Infraestrutura como serviço (IaaS)**: o provedor opera a infraestrutura física e a virtualização. Você gerencia o sistema operacional, o runtime, a aplicação e os dados. As máquinas virtuais do Compute Engine são IaaS. Benefício: máximo controle e compatibilidade com software existente. Contrapartida: você aplica patches e opera mais coisas.
- **Plataforma como serviço (PaaS)**: o provedor também opera o sistema operacional e o runtime. Você traz código e dados. Cloud Run e App Engine são exemplos. Benefício: os desenvolvedores focam no código; a escala é tratada por eles. Contrapartida: menos controle sobre a plataforma subjacente.
- **Software como serviço (SaaS)**: o provedor entrega uma aplicação completa. Você configura e gerencia seus dados e usuários. Google Workspace e Looker são exemplos de software entregue como serviço. Benefício: adoção mais rápida, nenhum trabalho de infraestrutura. Contrapartida: menos personalização.

| Camada | Local | IaaS | PaaS | SaaS |
|---|---|---|---|---|
| Aplicação e dados | Você | Você | Você | O provedor opera o app; você é dono dos dados e configurações |
| Runtime e SO | Você | Você | Provedor | Provedor |
| Virtualização e servidores | Você | Provedor | Provedor | Provedor |
| Instalações e rede | Você | Provedor | Provedor | Provedor |

A regra geral: ao ir de IaaS em direção a SaaS, você abre mão de controle e ganha velocidade e menos trabalho operacional.

### A responsabilidade compartilhada segue o modelo

As tarefas de segurança seguem a mesma divisão. Em todos os modelos, o cliente continua responsável por seus dados, seus usuários e quem tem acesso. No IaaS o cliente também aplica patches no sistema operacional convidado. No SaaS, o provedor faz quase todo o resto.

## Como funciona na prática

O diretor de TI associa cada novo sistema a um modelo de nuvem e a um modelo de serviço.

```text
System                       Cloud model    Service model   Why
Patient records (EHR)        private/on-prem none (stays)   regulator review open
Records analytics            hybrid         PaaS (BigQuery) query copies of data in the cloud
Clinic chain booking app     multicloud     SaaS (vendor)   came with the acquisition
New patient portal           public cloud   PaaS (Cloud Run) small team, needs to scale
Legacy imaging server        public cloud   IaaS (VMs)      vendor supports only its own OS image
Staff email and documents    public cloud   SaaS            no reason to run it ourselves
```

### Lendo o resultado

O hospital é ao mesmo tempo híbrido (local mais Google Cloud) e multicloud (Google Cloud mais outro provedor). Cada novo sistema recebe o modelo de serviço mais gerenciado que ainda atende suas necessidades. O servidor legado de imagens precisa de IaaS porque o fornecedor certifica apenas uma imagem específica de sistema operacional. O portal do paciente fica com PaaS, para que os dois desenvolvedores não precisem aplicar patches em servidores.

### Quando revisar

A escolha não é permanente. Quando a análise do regulador terminar, o sistema de prontuários poderá ir para o Google Cloud. Uma VM migrada como está poderá ser reconstruída depois como um serviço PaaS em contêiner. Os líderes devem esperar que essa combinação mude com o tempo.

## Armadilhas comuns

- **Chamar de multicloud qualquer uso de dois ambientes.** Local mais uma nuvem pública é híbrido. Multicloud significa duas ou mais nuvens públicas.
- **Escolher IaaS por hábito.** Equipes acostumadas a servidores muitas vezes escolhem VMs quando uma plataforma gerenciada eliminaria o trabalho de patches e escala.
- **Achar que SaaS elimina toda a responsabilidade do cliente.** Você ainda gerencia usuários, acessos e seus dados.
- **Ignorar custos de conexão e governança.** Híbrido e multicloud exigem rede, identidade e monitoramento que atravessam ambientes.
- **Tratar a nuvem privada como automaticamente mais segura.** A segurança depende de controles e operação, não apenas do local.

## Foco do exame

- Associar uma situação de negócio a nuvem privada, nuvem híbrida ou multicloud, com benefício e contrapartida.
- Explicar quem gerencia o quê em IaaS, PaaS e SaaS.
- Escolher o modelo de serviço que equilibra controle com velocidade e esforço operacional.
- Reconhecer que a responsabilidade por dados e acessos fica com o cliente em todos os modelos.

## Resumo

- Nuvem privada: dedicada a uma organização, mais controle, mais custo.
- Nuvem híbrida: local mais nuvem pública, conectados.
- Multicloud: dois ou mais provedores de nuvem pública.
- IaaS dá mais controle; SaaS dá menos trabalho; PaaS fica no meio.
- Ir em direção ao SaaS troca controle por velocidade e menos operação.
- O cliente sempre é dono de seus dados, usuários e decisões de acesso.
