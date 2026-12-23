---
id: netp-l-3.3
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-3.3]
lang: pt-br
title: "Recuperação de desastres: RPO, RTO, sites de recuperação e alta disponibilidade"
summary: "Conceitos de recuperação de desastres e disponibilidade para redes: RPO, RTO, MTTR e MTBF, sites frios, mornos e quentes, projetos ativo-ativo e ativo-passivo, backups e testes de DR."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/recovery_point_objective
    title: "Recovery point objective (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["recovery point objective"]
  - url: https://csrc.nist.gov/glossary/term/recovery_time_objective
    title: "Recovery time objective (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["recovery time objective"]
  - url: https://csrc.nist.gov/pubs/sp/800/34/r1/final
    title: "NIST SP 800-34 Rev. 1, Contingency Planning Guide"
    checked: 2026-11-24
    expect: ["contingency planning"]
  - url: https://csrc.nist.gov/glossary/term/hot_site
    title: "Hot site (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["hot site"]
  - url: https://csrc.nist.gov/glossary/term/warm_site
    title: "Warm site (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["warm site"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Falha de storage testa velocidade de restauração frente ao RTO
Um escritório regional de seguros perdeu o prédio por três dias depois que um cano estourou e inundou o térreo, incluindo a sala de servidores e de rede. A equipe não conseguia atender ligações de clientes nem abrir os arquivos das apólices. A seguradora tinha backups, mas estavam em um NAS na mesma sala. Agora a diretoria pergunta ao gerente de TI: por quanto tempo podemos ficar parados, quanto de dados podemos perder e quanto custaria fazer melhor? Esta lição dá o vocabulário e as opções para responder a essa pergunta.
:::

## Comparar RPO, RTO, MTBF, MTTR e sites frio, morno e quente

### Os números-chave

- **Recovery point objective (RPO)**: a quantidade máxima de dados, medida em tempo, que o negócio aceita perder. Um RPO de 4 horas significa backups ou replicação pelo menos a cada 4 horas.
- **Recovery time objective (RTO)**: o tempo máximo para restaurar um serviço depois de uma interrupção.
- **Tempo máximo tolerável de parada (MTD)**: a parada mais longa antes que o dano se torne inaceitável. O RTO deve ser menor que o MTD.
- **Tempo médio entre falhas (MTBF)**: tempo médio que um componente funciona antes de falhar. Quanto maior, melhor.
- **Tempo médio para reparo ou restauração (MTTR)**: tempo médio para consertar. Quanto menor, melhor.

Uma **análise de impacto no negócio (BIA)** identifica os processos críticos e seus RPO, RTO e MTD, e é o ponto de partida de qualquer plano.

### Sites de recuperação

| Tipo de site | O que está pronto | Tempo de recuperação | Custo |
|---|---|---|---|
| Site frio | Espaço, energia, refrigeração, talvez circuitos de rede; sem equipamentos nem dados | De dias a semanas | O menor |
| Site morno | Equipamentos instalados, alguma conectividade, dados restaurados a partir de backups | De horas a dias | Médio |
| Site quente | Equipamentos, dados atuais (replicados), prontos para assumir | De minutos a horas | O maior |
| Site na nuvem | Recursos em um provedor de nuvem, iniciados ou escalados sob demanda | De minutos a horas, depende do projeto | Pagamento pelo uso mais a replicação |

### Projetos de alta disponibilidade

- **Ativo-passivo**: um sistema atende o tráfego, e um standby assume em caso de falha (por exemplo, um par de firewalls). Simples, mas o standby precisa ser testado.
- **Ativo-ativo**: os dois sistemas atendem o tráfego ao mesmo tempo e dividem a carga; se um falha, o outro leva tudo. Cada um precisa ser dimensionado para carregar a carga total sozinho.
- **Redundância** em cada camada: dois circuitos de Internet de provedores e caminhos diferentes, fontes de energia redundantes, agregação de links, protocolos de redundância de primeiro salto (VRRP, HSRP) para os gateways padrão, firewalls em cluster.
- **Diversidade**: dois circuitos que compartilham o mesmo duto ou o mesmo armário de rua falham juntos. Peça aos provedores diversidade de caminho.

### Backups

- Backups **completos**, **incrementais** (mudanças desde o último backup de qualquer tipo) e **diferenciais** (mudanças desde o último backup completo) trocam o tempo de backup pelo tempo de restauração.
- A **regra 3-2-1**: três cópias dos dados, em duas mídias diferentes, com uma cópia fora do local (ou offline, ou imutável, o que também protege contra ransomware).
- Faça backup das **configurações dos dispositivos de rede** além dos dados.
- **Snapshots** são rápidos, mas muitas vezes ficam no mesmo sistema; não substituem backups fora do local.

### Testando o plano

Um plano que nunca foi testado costuma falhar. Os métodos de teste, do mais leve ao mais pesado:

- **Exercício de mesa (tabletop)**: percorrer um cenário em uma reunião.
- **Testes de validação**: restaurar um backup, fazer o failover de um sistema.
- **Processamento paralelo**: rodar o site de recuperação ao lado da produção.
- **Failover completo**: mover a produção para o site de recuperação.

Registre os tempos reais de recuperação e compare-os com o RTO.

### Documentos de contingência

Um **plano de continuidade de negócios (BCP)** mantém o negócio funcionando durante uma interrupção (pessoas, processos, locais alternativos de trabalho); um **plano de recuperação de desastres (DRP)** restaura os sistemas de TI. Ambos listam contatos, papéis, autoridade de decisão, modelos de comunicação e runbooks passo a passo. Mantenha cópias impressas ou offline, porque os documentos precisam estar acessíveis quando a rede não estiver.

## Alinhar replicação e clusters HA aos SLAs do negócio

O gerente de TI faz uma BIA rápida com os chefes de departamento:

| Serviço | RPO | RTO | Observações |
|---|---|---|---|
| Sistema telefônico (PBX na nuvem) | n/a | 1 hora | Precisa de Internet em qualquer site |
| Banco de dados de apólices | 15 minutos | 4 horas | Voltado para o cliente |
| Compartilhamentos de arquivos | 24 horas | 2 dias | Interno |
| E-mail | n/a (nuvem) | 1 hora | Já está em um serviço SaaS |

Recomendações:

1. **Banco de dados de apólices**: replicar a cada 5 minutos para um ambiente de recuperação na nuvem (um site morno na nuvem), com um runbook para iniciá-lo em menos de 2 horas.
2. **Compartilhamentos de arquivos**: backups noturnos para um backup imutável na nuvem, mais snapshots locais para restaurações rápidas de arquivos isolados.
3. **Rede**: dois circuitos de Internet de dois provedores, com pontos de entrada diferentes no prédio; um par de firewalls em modo ativo-passivo; backups noturnos das configurações de todos os dispositivos de rede para a nuvem.
4. **Pessoas**: os notebooks da equipe podem trabalhar de casa com VPN e com o aplicativo de telefone na nuvem, o que cobre o RTO do telefone mesmo se o prédio for perdido.
5. **Testes**: um exercício de mesa a cada trimestre e um teste completo de failover do banco de dados duas vezes por ano.

A diretoria aprova o custo depois de compará-lo com a parada de três dias, que custou mais em negócios perdidos do que o orçamento anual de DR.

Faça testes cronometrados de restauração pelo menos duas vezes por ano.

:::predict Qual métrica define o tempo máximo aceitável de perda de dados em uma queda?
O Recovery Point Objective (RPO) determina a perda tolerável e orienta a frequência de backup.
:::

:::warning Evitar depender de backups não testados ou réplicas em uma só região
- **Backups na mesma sala da produção.** Uma inundação ou um incêndio destrói os dois. Mantenha uma cópia fora do local ou na nuvem.
- **Nunca testar restaurações.** Backups podem estar incompletos ou corrompidos. Restaure regularmente.
- **Dois circuitos no mesmo caminho físico.** Uma escavadeira corta os dois. Peça diversidade de caminho.
- **Nós ativo-ativo dimensionados em 50 por cento cada.** Quando um falha, o outro não aguenta a carga. Dimensione cada um para a carga total.
- **RTO definido sem o negócio.** Palpites de TI não batem com as necessidades do negócio. Use uma BIA.
- **Esquecer as configurações dos dispositivos de rede.** Reconstruir um firewall de memória atrasa a recuperação. Faça backup delas.
- **Esquecer pessoas e acessos no plano.** A equipe precisa saber para onde ir, como se conectar e a quem ligar. Um plano que cobre servidores, mas não a capacidade de VPN, os notebooks e as listas de contatos, falha na primeira manhã de um desastre.
:::

:::exam-lens Avaliar níveis de site de recuperação e disponibilidade
- Definir RPO, RTO, MTD, MTBF e MTTR e aplicá-los a um cenário.
- Comparar sites de recuperação frios, mornos, quentes e na nuvem.
- Explicar projetos ativo-ativo e ativo-passivo, e a redundância em cada camada.
- Explicar os tipos de backup, a abordagem 3-2-1 e os métodos de teste de DR.

Pontos principais:

- O RPO limita a perda de dados; o RTO limita a parada; ambos vêm de uma análise de impacto no negócio.
- Sites de recuperação trocam custo por tempo de recuperação: frio, morno, quente, nuvem.
- Componentes redundantes e diversos, e pares de alta disponibilidade, eliminam pontos únicos de falha.
- Backups precisam de cópias fora do local ou imutáveis, e de testes de restauração regulares.
- Teste o plano e compare os tempos reais de recuperação com as metas.
:::
