---
id: cysa-l-1.1c
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-1.1
lang: pt-br
title: 'Arquitetura de rede e nuvem para analistas: segmentação, NAC, SASE e responsabilidade compartilhada'
summary: Como o desenho da rede, o acesso baseado em identidade e os modelos de nuvem mudam onde um analista consegue observar e interromper um
  ataque.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/207/final
  title: SP 800-207, Zero Trust Architecture (NIST)
  checked: 2026-11-23
  expect:
  - zero trust
- url: https://csrc.nist.gov/glossary/term/attack_surface
  title: Attack surface (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - attack surface
- url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
  title: SP 800-53 Rev. 5, Security and Privacy Controls (NIST)
  checked: 2026-11-23
  expect:
  - controls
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
Uma rede varejista migra os servidores de ponto de venda para um provedor de nuvem e adiciona uma conexão SD-WAN a cada loja. Duas semanas depois, o notebook de um gerente de loja é infectado. O SOC descobre que o notebook podia alcançar a sub-rede de processamento de cartões porque as lojas compartilhavam uma VLAN plana. Enquanto isso, a equipe de nuvem diz que o provedor é responsável pela segurança. O incidente ensina duas lições: o desenho da rede determina até onde uma infecção pode se espalhar, e os modelos de nuvem definem quem responde pelos logs e controles. Pedem que você revise o desenho e indique o que deve mudar.
:::

## O que você precisa saber

### Segmentação e zonas

A segmentação divide a rede em zonas com níveis de segurança semelhantes e caminhos controlados entre elas. É a forma mais eficaz de limitar a movimentação lateral.

- **VLANs e sub-redes** separam domínios de broadcast. Uma VLAN, sozinha, não garante segurança. A filtragem entre VLANs é que importa. Se um switch Layer 3 encaminhar tráfego livremente entre elas, há separação sem controle.
- **Zonas de firewall** definem níveis de confiança, como usuários, servidores, DMZ, administração, convidados e OT, com regras explícitas entre as zonas. Negue por padrão e permita somente o que a aplicação exige.
- **Microssegmentação** aplica regras no nível da carga de trabalho, geralmente por meio de um agente no host ou de uma política do hypervisor. Assim, até dois servidores na mesma sub-rede só se comunicam quando permitido.
- **DMZ.** Zona semiconfiável para serviços voltados à internet. O comprometimento de um host da DMZ não deve abrir caminho até dados internos.
- **Jump hosts e bastions.** Pontos de entrada reforçados e monitorados para administração, que impedem o acesso a protocolos de gerenciamento a partir de redes de usuários.
- **Gerenciamento out-of-band** em uma rede separada para controladores de hardware, como iDRAC, iLO e IPMI, que têm muitos privilégios e costumam receber poucos patches.

Isso interessa aos analistas porque cada limite de zona é um ponto de registro. Uma conexão negada da zona de convidados à zona de servidores é um sinal claro. Em uma rede plana, nada é negado e, portanto, nada é registrado.

### Controle de acesso à rede e acesso baseado em identidade

- **NAC (802.1X).** Uma porta de switch ou rede Wi-Fi só permite a conexão de um dispositivo após autenticação e o coloca em uma VLAN de acordo com sua identidade e postura. Dispositivos não gerenciados vão para uma VLAN de quarentena.
- **Zero Trust Network Access (ZTNA).** Concede acesso por aplicação após verificar usuário, dispositivo e contexto, em vez de uma VPN ampla que expõe a rede inteira. O NIST SP 800-207 descreve os componentes lógicos: um mecanismo e um administrador de políticas tomam decisões, e pontos de aplicação permitem ou negam a sessão.
- **Secure Access Service Edge (SASE).** Conjunto de serviços de rede fornecidos pela nuvem, como SD-WAN, combinado com serviços de segurança, como secure web gateway, CASB, ZTNA e firewall como serviço. Security Service Edge (SSE) é a parte de segurança. Esses serviços ficam entre usuários e aplicações e geram logs detalhados, mas também se tornam dependências e alvos de alto valor.
- **Software-defined networking e SD-WAN.** Controladores centrais distribuem políticas aos dispositivos de borda. Isso ajuda a manter a consistência, mas cria risco se o controlador for comprometido ou configurado incorretamente.

### Modelos de serviço em nuvem e responsabilidade compartilhada

| Modelo | O provedor gerencia | Você gerencia |
| --- | --- | --- |
| IaaS | Hardware, hypervisor, rede física | Sistema operacional convidado, patches, regras de rede, identidades, dados |
| PaaS | Também o sistema operacional e o runtime | Código da aplicação, identidades, dados, configuração |
| SaaS | Também a aplicação | Configuração do tenant, usuários, dados, política de acesso |

Para o SOC, a responsabilidade do provedor pela plataforma não inclui um bucket de armazenamento mal configurado, uma função com permissões excessivas ou um log de auditoria desabilitado. O plano de controle da nuvem, como AWS CloudTrail, Azure Activity Log e Google Cloud Audit Logs, registra quem alterou o quê. Habilite esses logs em todas as contas e envie-os a um bucket que invasores com privilégios administrativos não possam excluir.

Outros conceitos de nuvem que você deve reconhecer:

- **Infrastructure as code** (Terraform, CloudFormation, Bicep): configuração em arquivos que podem ser examinados em busca de parâmetros arriscados antes da implantação.
- **Contêineres e Kubernetes:** cargas de trabalho de curta duração. Logs e artefatos forenses desaparecem quando um pod é reagendado, a menos que sejam coletados externamente.
- **Funções serverless:** você não tem um sistema operacional para corrigir ou consultar, então depende dos logs da plataforma e da aplicação.
- **Identidade como perímetro:** na nuvem, credenciais ou chaves de acesso roubadas costumam importar mais que um firewall.

### Análise da superfície de ataque

O NIST define superfície de ataque como o conjunto de pontos no limite de um sistema em que um usuário não autorizado pode tentar entrar ou extrair dados. Analistas usam esse conceito para responder: "o que poderia ser alcançado a partir daqui?" Cada serviço exposto, conta de usuário, chave de API e integração de terceiros faz parte dessa superfície.

## Como funciona na prática

Revise o desenho da rede varejista em três etapas.

**1. Mapeie os fluxos.** Desenhe quem precisa se comunicar para o negócio funcionar. Notebooks das lojas precisam do proxy web e da aplicação de inventário. Terminais de ponto de venda precisam somente do gateway de pagamento. Nenhum dispositivo da loja precisa alcançar diretamente a sub-rede de processamento de cartões.

**2. Escreva as regras.** Um conjunto de regras com negação padrão entre zonas pode ter esta forma, usando sintaxe genérica:

```text
# zone: store-user -> zone: store-pos
deny   any  -> store-pos         log
# zone: store-pos -> zone: payment-gw
allow  tcp/443 store-pos -> payment-gw  log
# zone: store-user -> zone: internet-proxy
allow  tcp/8080 store-user -> proxy     log
deny   any any log
```

**3. Adicione detecção nos limites.** A palavra-chave `log` é importante. Com as novas regras, a tentativa do notebook infectado de varrer a sub-rede do ponto de venda gera registros de fluxo negado que uma regra do SIEM pode contar.

```text
index=fw action=deny src_zone=store-user dest_zone=store-pos
| stats dc(dest_ip) as targets, dc(dest_port) as ports, count by src_ip
| where targets > 20 OR ports > 50
```

**4. Verifique a nuvem.** No console do provedor, confirme que o log de auditoria está habilitado em cada assinatura, que os logs são exportados para uma conta protegida e que há alertas para mudanças em grupos de segurança e para a criação de chaves de acesso do usuário root.

**5. Defina as responsabilidades.** Escreva uma matriz de uma página: o provedor corrige o hypervisor; você corrige os sistemas operacionais convidados, revisa mudanças em grupos de segurança e não deve esperar que o SOC do provedor monitore seu tenant.

## Comparação de métodos de acesso remoto

| Método | Vantagem | Limitação |
| --- | --- | --- |
| VPN full-tunnel | Familiar, inspeção central | O usuário entra na rede e pode haver ampla movimentação lateral |
| VPN split-tunnel | Menor carga | O tráfego de internet ignora a inspeção |
| ZTNA | Acesso por aplicação, verificação do dispositivo | Exige maturidade de identidade e inventário |
| Jump host com MFA | Ponto de auditoria claro | Etapa adicional, precisa ser reforçado |
| RDP ou SSH direto pela internet | Nenhuma vantagem relevante | Tráfego constante de força bruta e tentativas de exploração |

:::predict Evidência: dispositivos de usuários da loja precisam do proxy e do serviço de inventário, terminais de PDV precisam do gateway de pagamento e o registro do plano de controle na nuvem está habilitado em cada assinatura. Qual limite o analista deve validar primeiro quando há suspeita sobre um laptop da loja?
Verifique se o caminho entre usuários da loja e o PDV é negado e registrado; depois examine os registros de fluxo relevantes. O mapa de inventário define a comunicação necessária. O rótulo de uma VLAN, por si só, não comprova isolamento. Confirme a regra e a telemetria na política e nos logs efetivos.
:::

:::warning Erros comuns
- **Tratar uma VLAN como limite de segurança.** Sem filtragem e registro entre VLANs, não há separação efetiva.
- **Supor que o provedor de nuvem monitora seu tenant.** A responsabilidade do provedor termina na plataforma. A configuração, as identidades e os dados são seus.
- **Deixar os logs de auditoria para depois.** Logs de auditoria da nuvem que nunca foram habilitados não podem ser recuperados após o incidente.
- **Isentar redes de gerenciamento do monitoramento.** Invasores gostam da rede considerada "somente para administradores".
- **Confiar demais em SASE ou ZTNA como solução mágica.** Eles concentram logs e políticas, o que ajuda, mas dependem de dados corretos de identidade e dispositivo.
- **Esquecer cargas de trabalho efêmeras.** Evidências de contêineres e funções serverless desaparecem se não forem enviadas para fora do nó.
:::

:::exam-lens Foco do exame
- Escolha entre segmentação, microssegmentação, NAC e ZTNA para um risco descrito.
- Explique as responsabilidades em IaaS, PaaS e SaaS e o que isso significa para o registro de logs.
- Reconheça a redução da superfície de ataque como objetivo de desenho que facilita a detecção.
- Identifique onde o analista terá melhor visibilidade e onde ainda há pontos cegos.
- Descreva por que identidade e postura do dispositivo são centrais nas decisões Zero Trust.
:::

## Resumo

- A segmentação limita a movimentação lateral e cria pontos de controle registrados. A filtragem importa mais que o nome da VLAN.
- NAC, ZTNA e SASE vinculam o acesso à identidade e ao estado do dispositivo, mas criam novas dependências.
- A segurança na nuvem é compartilhada: você responde pela configuração, identidades, dados e logs de auditoria.
- Habilite e proteja os logs do plano de controle desde o início.
- Contêineres e funções efêmeros precisam enviar logs para fora do ambiente.
- Reduza primeiro a superfície de ataque e monitore o que permanecer.
