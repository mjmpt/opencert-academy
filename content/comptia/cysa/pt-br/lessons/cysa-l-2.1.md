---
id: cysa-l-2.1
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-2.1
lang: pt-br
title: Como escolher o método adequado de varredura de vulnerabilidades
summary: Descoberta de ativos, varreduras internas e externas, varreduras autenticadas e baseadas em agente, métodos passivos e ativos e cuidados
  especiais com sistemas frágeis.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/115/final
  title: SP 800-115, Technical Guide to Information Security Testing and Assessment (NIST)
  checked: 2026-11-23
  expect:
  - technical guide to information security testing
- url: https://www.cisecurity.org/cis-benchmarks
  title: CIS Benchmarks (Center for Internet Security)
  checked: 2026-11-23
  expect:
  - benchmarks
- url: https://csrc.nist.gov/glossary/term/attack_surface
  title: Attack surface (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - attack surface
- url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
  title: SP 800-40 Rev. 4, Enterprise Patch Management Planning (NIST)
  checked: 2026-11-23
  expect:
  - patch management
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Cenário
A varredura trimestral de vulnerabilidades de um hospital informa 40 achados na rede de dispositivos médicos e 6.000 na rede corporativa. Três semanas depois, um fabricante de bombas de infusão avisa que uma varredura sem autenticação travou duas bombas durante um teste. Ao mesmo tempo, os auditores querem provas de que todos os servidores são examinados com credenciais. Você precisa de uma abordagem completa para servidores, cuidadosa com dispositivos frágeis e clara sobre o que cada método consegue ou não detectar.
:::

## O que você precisa saber

### O que uma varredura de vulnerabilidades faz

Um scanner de vulnerabilidades descobre ativos, identifica serviços e versões de software e compara os resultados com um banco de dados de falhas e configurações incorretas conhecidas. O NIST SP 800-115, guia técnico de testes e avaliações de segurança da informação, trata a varredura como uma entre várias técnicas de análise e teste, junto com revisão de documentos e logs e testes de penetração. A varredura encontra problemas conhecidos em escala. Não prova que um problema é explorável e não encontra falhas desconhecidas.

### Como escolher o método: as principais decisões

**Com credenciais (autenticada) ou sem credenciais.**

- Uma varredura sem credenciais vê o sistema como um desconhecido na rede: portas abertas, banners e serviços expostos. Mostra o ponto de vista do invasor, encontra menos problemas e depende mais de inferências.
- Uma varredura autenticada faz login por SSH, WinRM, SMB ou token de API e examina pacotes instalados, níveis de patch, configurações de registro e arquivos de configuração. Encontra muito mais problemas, com menos falsos positivos, porque lê fatos em vez de inferi-los de banners. Exige uma conta dedicada de varredura com o menor privilégio possível, protegida como qualquer outra credencial privilegiada.

**Com agente ou sem agente.**

- Agentes são executados no host e enviam dados a um console. Eles examinam notebooks fora da rede, dispensam credenciais de entrada e fornecem resultados contínuos. O custo é implantar e manter software.
- A varredura sem agente usa a rede e as credenciais de um scanner. É adequada para servidores e dispositivos de rede que não aceitam agentes, mas depende de alcance de rede e de uma agenda.

**Ativa ou passiva.**

- Varreduras ativas enviam sondas. São precisas, mas podem afetar sistemas frágeis.
- A varredura passiva observa o tráfego por uma porta espelhada ou dados de fluxo e monta um inventário e uma lista de falhas sem tocar nos dispositivos. É a opção mais segura para equipamentos industriais e médicos, mas só vê o que se comunica.

**Interna ou externa.** Uma varredura externa pela internet mostra o que um invasor pode alcançar. Uma interna mostra o que um usuário ou malware na rede interna consegue acessar. São necessárias ambas.

**Camadas de rede, host e aplicação.** Uma varredura de rede identifica serviços expostos. Uma varredura de host verifica patches e configurações. A varredura web e de APIs, ou teste dinâmico, encontra falhas de aplicação como injeção e controle de acesso quebrado. Análise de composição de software e análise estática examinam código e bibliotecas antes do lançamento. Scanners de contêineres e infraestrutura como código identificam problemas em imagens e templates.

### Verificação de benchmarks e conformidade

Varreduras de conformidade verificam o sistema em relação a uma linha de base, como CIS Benchmark, em vez de uma lista de CVEs. Os CIS Benchmarks são guias de configuração consensuais para sistemas operacionais, serviços em nuvem e aplicações. Um host pode não ter patches pendentes e ainda assim falhar no benchmark porque SMBv1 está habilitado.

### A descoberta vem primeiro

Não é possível verificar ativos desconhecidos. A descoberta de ativos cria o inventário usando buscas de rede, registros DHCP e DNS, APIs da nuvem e dados de gerenciamento de endpoints. O NIST define superfície de ataque como o conjunto de pontos em que um usuário não autorizado pode tentar entrar ou extrair dados; o inventário é seu mapa. TI paralela, servidores de teste esquecidos e recursos de nuvem fora do escopo de varredura são surpresas comuns.

## Como funciona na prática

Para o hospital, monte um plano de varredura que trate cada zona de maneira diferente.

| Zona | Método | Motivo |
| --- | --- | --- |
| Servidores corporativos | Autenticada, sem agente, semanal | Mostra com precisão o nível dos patches |
| Notebooks | Com agente, contínua | Saem da rede interna |
| DMZ e serviços expostos à internet | Sem autenticação externamente todo mês e autenticada internamente | Mostra a visão externa e os fatos locais |
| Dispositivos médicos | Monitoramento passivo e varredura ativa aprovada pelo fabricante durante manutenção | São frágeis e críticos para a segurança |
| Contas na nuvem | Avaliação de postura por API, diária | Configurações mudam rapidamente |
| Aplicações web | Varredura dinâmica autenticada em staging e análise de código no pipeline | Encontra falhas antes do lançamento |

**Etapa 1: descobrir.** Uma varredura de ping e dados ARP localizam hosts. Compare o resultado com o banco de dados de gerenciamento de configuração (CMDB).

```text
$ nmap -sn 10.20.0.0/22 -oG - | grep Up | wc -l
913
CMDB lists 847 assets in this range. 66 unknown hosts to investigate.
```

**Etapa 2: configurar o perfil.** Para servidores, habilite verificações autenticadas com uma conta dedicada.

```text
Política de varredura: Servers-Credentialed
  Credenciais: svc-vulnscan (chave SSH, sudo para comandos somente leitura; administrador local do Windows via cofre LAPS)
  Intervalo de portas: padrão + 1-65535 somente na DMZ
  Máximo de hosts simultâneos: 20
  Máximo de verificações por host: 4
  Somente verificações seguras: ATIVADO
  Janela de execução: sáb. 01:00-05:00
```

**Etapa 3: confirmar as credenciais.** Se uma varredura autenticada não consegue fazer login, pode passar silenciosamente a uma varredura sem credenciais. Verifique o resultado do plugin “autenticação bem-sucedida” em cada host.

```text
Resumo do resultado de autenticação
  Autenticação bem-sucedida: 801 hosts
  Falha de autenticação: 38 hosts -> corrigir: chave expirada, bloqueio de firewall, restrições remotas do UAC
  Não tentada: 8 hosts -> fora do escopo
```

Sem essa verificação, um relatório limpo em 38 hosts não significa nada.

**Etapa 4: usar outro método em dispositivos frágeis.** Combine com o fabricante um perfil seguro. Use descoberta passiva na VLAN médica e uma varredura ativa limitada à descoberta de hosts e identificação de serviços, em uma janela de manutenção, com a equipe clínica de sobreaviso e um plano de reversão para cada classe de dispositivo.

**Etapa 5: registrar exceções.** Dispositivos que não podem ser examinados devem entrar em um registro com a justificativa, o controle compensatório, como segmentação ou ausência de rota para a internet, e uma data de revisão.

## Comparação de métodos

| Método | O que identifica | Vantagem | Limitação |
| --- | --- | --- | --- |
| Sem credenciais | Portas abertas, banners | Mostra a visão do invasor, não exige acesso | Não vê problemas locais, depende de inferências |
| Autenticado | Patches, configurações | Preciso e detalhado | As credenciais precisam de proteção |
| Com agente | Host visto de dentro | Cobre hosts móveis e fora da rede | Exige implantar e manter agentes |
| Passivo | Tráfego | Seguro para OT e dispositivos médicos | Não vê sistemas silenciosos |
| Ativo | Sondas no alvo | Preciso e completo | Pode interromper sistemas frágeis |
| Varredura dinâmica de aplicação | Aplicação em execução | Observa comportamento real | Exige instância de teste, não cobre tudo |
| Análise estática e de composição | Código e bibliotecas | Ocorre cedo no pipeline | Os achados podem não ser alcançáveis |

:::predict Uma varredura autenticada informa autenticação bem-sucedida em 801 servidores, falha em 38 e não lista 66 hosts encontrados durante a descoberta. A equipe pode declarar cobertura completa de vulnerabilidades?
Não. Os resultados mostram duas lacunas de cobertura. Investigue as 38 falhas de autenticação, pois esses hosts talvez tenham recebido apenas uma visão de rede limitada. Reconcilie os 66 hosts descobertos com o inventário de ativos, os registros de propriedade e as exclusões aprovadas. Inclua-os no escopo ou documente por que estão fora dele. Informe o método de varredura e o estado de autenticação por grupo de ativos, não apenas a contagem total de constatações. Para dispositivos médicos, use o método passivo aprovado ou acordado com o fornecedor e declare seus limites de visibilidade. Agende uma nova varredura depois de corrigir o acesso ou o escopo; em seguida, compare os resultados com o inventário original para sustentar com evidências a declaração de conclusão.
:::

:::warning Erros comuns
- **Tratar falha de autenticação como host limpo.** Confirme sempre se as credenciais funcionaram.
- **Examinar sistemas frágeis de produção como se fossem servidores comuns.** Uma varredura pode travar um dispositivo. Siga a orientação do fabricante, use janelas e perfis seguros.
- **Manter contas de varredura com privilégios de administrador de domínio.** Use o menor privilégio e guarde as credenciais em um cofre.
- **Examinar somente ativos conhecidos.** Faça descoberta primeiro e trate hosts desconhecidos como achados.
- **Depender de um único método.** Uma varredura externa não identifica patches ausentes, e uma autenticada não mostra o que o firewall expõe.
- **Fazer varreduras com pouca frequência.** Uma varredura trimestral deixa 90 dias entre verificações, mais tempo do que muitos exploits levam para aparecer.
:::

:::exam-lens Foco do exame
- Escolha entre varreduras autenticadas ou não, com agente ou sem agente, ativas ou passivas, conforme o ativo e o risco.
- Explique por que descoberta e inventário vêm antes da varredura.
- Diferencie varredura de vulnerabilidades, benchmark de configuração e teste de penetração.
- Reconheça cuidados especiais para OT, dispositivos médicos e outros sistemas frágeis.
- Identifique problemas de escopo, autenticação e frequência em um cenário.
:::

## Resumo

- Scanners comparam software e configurações descobertos com falhas conhecidas; não provam explorabilidade.
- Varreduras autenticadas são precisas e exigem contas protegidas com privilégio mínimo; as sem credenciais mostram a visão externa.
- Agentes ajudam em dispositivos móveis; varreduras passivas protegem dispositivos frágeis.
- Inventário e descoberta vêm primeiro. Todo ativo que não pode ser examinado precisa de controle compensatório documentado.
- Combine varreduras externas, internas, de host, de aplicação e de configuração.
