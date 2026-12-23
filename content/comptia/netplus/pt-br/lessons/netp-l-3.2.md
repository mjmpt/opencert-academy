---
id: netp-l-3.2
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-3.2]
lang: pt-br
title: "Monitoramento de rede: SNMP, logs, dados de fluxo e métricas de desempenho"
summary: "Como monitorar redes: versões do SNMP, MIBs e traps, syslog e SIEM, NetFlow e IPFIX, captura de pacotes, espelhamento de portas e as métricas que importam (utilização, erros, latência, jitter, disponibilidade)."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc3411
    title: "RFC 3411, An Architecture for Describing SNMP Management Frameworks"
    checked: 2026-12-23
    expect: ["snmp"]
  - url: https://www.rfc-editor.org/rfc/rfc5424
    title: "RFC 5424, The Syslog Protocol"
    checked: 2026-12-23
    expect: ["syslog"]
  - url: https://www.rfc-editor.org/rfc/rfc7011
    title: "RFC 7011, IPFIX Protocol Specification"
    checked: 2026-12-23
    expect: ["ipfix"]
  - url: https://csrc.nist.gov/glossary/term/jitter
    title: "Jitter (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["jitter"]
  - url: https://csrc.nist.gov/glossary/term/siem
    title: "SIEM (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["security information and event management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Oscilação silenciosa em fibra passa despercebida até usuários ligarem
Um call center relata "voz picotada todas as manhãs entre 09:00 e 10:00". A equipe de rede não tem nenhum monitoramento além de checagens de ping, que mostram tudo "no ar". O gerente pede à equipe que encontre a causa e configure um monitoramento para que fique sabendo dos problemas antes dos atendentes. Esta lição trata das ferramentas que tornam uma rede observável e dos números que explicam as reclamações dos usuários.
:::

## Coletar métricas SNMP, Syslog, fluxos e baselines

### O que medir

| Métrica | Significado | Sinal de alerta típico |
|---|---|---|
| Disponibilidade (uptime) | O dispositivo ou link está no ar e respondendo | Abaixo da meta do SLA |
| Utilização de banda | Percentual da capacidade do link em uso | Sustentada acima de 70 a 80 % |
| Vazão (throughput) | Dados efetivamente entregues por segundo | Menor do que o esperado para o link |
| Latência | Atraso para um pacote atravessar a rede | Acima de cerca de 150 ms em um sentido, para voz |
| Jitter | Variação da latência entre pacotes | Acima de cerca de 30 ms, para voz |
| Perda de pacotes | Pacotes que nunca chegam | Acima de cerca de 1 % prejudica voz e vídeo |
| Erros de interface | Erros de CRC, runts, giants, descartes | Qualquer crescimento constante |
| CPU e memória | Recursos do dispositivo | Uso alto sustentado |
| Temperatura e energia | Ambiente | Acima dos limites do fabricante |

### SNMP

O **Simple Network Management Protocol** permite que um **gerente** (o sistema de monitoramento) leia dados de **agentes** nos dispositivos. Os dados são organizados em uma **Management Information Base (MIB)**, e cada valor tem um **identificador de objeto (OID)**. Operações: **Get** (ler um valor), **Set** (alterar um valor), **Walk** (ler uma árvore) e **Trap** ou **Inform** (o agente avisa o gerente). O SNMP usa UDP **161** para consultas e **162** para traps.

- **SNMPv1 e v2c** usam **community strings** enviadas em texto claro. A v2c acrescentou a recuperação em massa (bulk).
- **SNMPv3** acrescenta o **User-based Security Model** com autenticação e criptografia (authPriv). Use a v3 sempre que possível.

### Logs: syslog e SIEM

Os dispositivos enviam mensagens de evento com **syslog** (UDP ou TCP **514**, TLS na 6514) para um servidor central. Cada mensagem tem um **facility** e uma **severidade** de 0 (emergência) a 7 (debug). A coleta central permite pesquisar eventos entre dispositivos e mantê-los depois que um dispositivo reinicia. Um **SIEM** coleta logs de muitas fontes, correlaciona-os, gera alertas e guarda registros para investigações.

### Dados de fluxo

O **NetFlow** (Cisco) e o padrão **IPFIX** exportam resumos dos fluxos de tráfego: endereços e portas de origem e destino, protocolo, bytes e pacotes, carimbos de tempo. Um coletor de fluxos mostra **quem fala com quem e quanto**, sem capturar o conteúdo. O sFlow faz amostragem de pacotes para obter uma visão parecida.

### Captura de pacotes e espelhamento

Os **analisadores de pacotes** (Wireshark, tcpdump) gravam e decodificam pacotes para troubleshooting detalhado. Para capturar tráfego que não é endereçado à sua máquina, use o **espelhamento de portas** (SPAN) em um switch, que copia o tráfego de uma porta ou VLAN para uma porta de monitoramento, ou um **TAP** de rede, um dispositivo de hardware que copia o tráfego em linha.

### Outras ferramentas de monitoramento

- **Monitoramento baseado em API** e **telemetria em streaming** de dispositivos modernos.
- **Testes sintéticos** (sondas agendadas que medem o tempo de resposta a partir de sites diferentes).
- Ferramentas de **descoberta de rede** que mapeiam dispositivos e links.
- **Alertas** com limiares e escalonamento, além de painéis para tendências.

### Escolhendo sobre o que alertar

O monitoramento gera muito mais dados do que as pessoas conseguem ler, então decida o que merece um alerta:

- **Disponibilidade**: um dispositivo core, um uplink ou um circuito de Internet fora do ar.
- **Saturação**: utilização acima de um limite por um tempo sustentado (por exemplo, 80 por cento por 10 minutos), e não picos isolados.
- **Erros**: contadores de erro de interface que continuam subindo.
- **Qualidade**: latência, jitter ou perda acima das metas para voz e vídeo.
- **Ambiente**: falhas de temperatura, de fonte de energia ou de ventiladores.
- **Eventos de segurança**: mudanças de configuração, logins com falha, violações de port security.

Todo alerta precisa de um responsável e de uma primeira ação documentada. Alertas que ninguém atende devem ser ajustados ou removidos, porque ensinam as pessoas a ignorar o sistema de alertas. Painéis, relatórios e tendências de capacidade cobrem tudo o que é útil, mas não urgente.

## Separar picos normais de uso de anomalias

A equipe configura o monitoramento e investiga:

1. **SNMPv3** em todos os switches e roteadores, consultado a cada minuto para contadores de interface, CPU e memória:

```
snmp-server group MON v3 priv
snmp-server user nms MON v3 auth sha <auth-pass> priv aes 128 <priv-pass>
snmp-server host 10.0.99.20 version 3 priv nms
```

2. **Syslog** para um servidor central, na severidade 6 (informativa) e acima.
3. **Exportação IPFIX** do roteador de Internet para um coletor de fluxos.
4. **Testes sintéticos de voz** entre o call center e o provedor de VoIP a cada minuto, medindo latência, jitter e perda.

Na manhã seguinte, os gráficos mostram:

```
09:00-10:00  WAN link utilization 96 %   jitter 48 ms   loss 2.1 %
Top flow:    10.1.20.33 -> update CDN, 410 Mbps, TCP 443
```

Os dados de fluxo mostram um servidor de atualizações de software baixando grandes atualizações para todos os PCs dos atendentes às 09:00, saturando o link WAN. Os pacotes de voz ficam na fila atrás deles, causando jitter e perda. A correção: mover o agendamento das atualizações para as 02:00, e adicionar uma política de **QoS** que priorize a voz. Agora os alertas disparam quando a utilização da WAN fica acima de 80 por cento por 10 minutos, ou quando o jitter ultrapassa 30 ms.

Use SNMPv3 com autenticação e criptografia e Syslog sincronizado com NTP.

### Transformar um sintoma em um teste de monitoramento delimitado

No chamado do call center, registre juntos o período informado, o local, a aplicação e o impacto para os usuários. Compare uma linha de base de cinco minutos em um período tranquilo com o intervalo das 09:00 às 10:00. O coletor de fluxos identifica o servidor de atualizações e a CDN de destino. Os contadores das interfaces mostram uso sustentado da WAN e descartes crescentes. Sondas sintéticas de voz fornecem as medidas de jitter e perda que correspondem aos relatos dos atendentes. Um único pico alto no gráfico não deve acionar uma chamada de plantão: os limiares acordados são uso sustentado acima de 80 por cento por dez minutos ou jitter acima de 30 ms, e o alerta indica a pessoa de plantão e a primeira ação. Depois da mudança de agendamento, compare as mesmas métricas na mesma janela no próximo dia útil. Confirme que a tarefa de distribuição de software terminou, que a qualidade de voz voltou à linha de base e que o alerta foi encerrado. Mantenha a coleta SNMP e as notificações em um caminho de gerenciamento protegido com SNMPv3 authPriv e restrinja o acesso de leitura e gravação ao papel de monitoramento. Armazene os logs centralmente com horário sincronizado e proteja capturas de pacotes, pois elas podem conter dados de usuários ou aplicações. Se uma oscilação de link se repetir, faça uma captura SPAN curta somente na porta de monitoramento aprovada e encerre-a quando houver evidência suficiente. Anexe ao chamado o gráfico, o registro de fluxo, a mudança de configuração e a comparação posterior à mudança.

:::predict Qual mecanismo SNMP permite que um switch avise imediatamente sobre queda de link?
Um trap SNMP (ou inform) envia o evento de forma proativa ao NMS sem aguardar o próximo polling.
:::

:::warning Evitar usar community strings SNMPv1 ou SNMPv2c em redes roteadas
- **Monitorar apenas com ping.** Um dispositivo pode responder ao ping enquanto seus links estão saturados ou com erros. Monitore utilização, erros, latência e jitter.
- **SNMPv2c com a community "public" padrão.** Qualquer pessoa na rede pode ler os dados dos dispositivos. Use SNMPv3 com autenticação e privacidade.
- **Logs guardados somente nos dispositivos.** Eles se perdem em um reinício e são difíceis de pesquisar. Envie-os a um servidor central.
- **Capturar na porta errada.** Sem SPAN ou TAP, você vê apenas o seu próprio tráfego.
- **Alertar a cada pico.** As equipes passam a ignorá-los. Alerte sobre limiares sustentados e eventos importantes.
- **Sem linha de base.** Sem histórico, você não consegue saber se 60 por cento de utilização é normal.
- **Monitorar o sistema de monitoramento a partir dele mesmo.** Se o servidor de monitoramento ou o caminho de rede dele falha, ninguém recebe alertas. Adicione uma verificação externa de heartbeat, como um serviço na nuvem que espera uma mensagem a cada poucos minutos e dispara um alerta quando ela deixa de chegar.
:::

:::exam-lens Escolher protocolos e métricas para visibilidade proativa
- Escolher ferramentas de monitoramento para um cenário: SNMP (versões, MIB, OID, traps), syslog, SIEM, dados de fluxo, captura de pacotes, espelhamento de portas.
- Conhecer as portas: SNMP 161/162, syslog 514.
- Interpretar métricas: utilização, vazão, latência, jitter, perda e erros de interface.
- Explicar alertas, linhas de base e painéis.

Pontos principais:

- Monitore disponibilidade, utilização, erros, latência, jitter e perda, e não apenas o ping.
- O SNMPv3 lê dados dos dispositivos com segurança; os traps enviam alertas.
- Syslog e SIEM centralizam e correlacionam eventos.
- NetFlow e IPFIX mostram quem fala com quem; a captura de pacotes com SPAN ou TAP mostra os detalhes.
- Linhas de base e limiares de alerta bem definidos transformam dados em alertas precoces.
:::
