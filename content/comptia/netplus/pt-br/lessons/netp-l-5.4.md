---
id: netp-l-5.4
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-5.4]
lang: pt-br
title: "Solução de problemas de desempenho: congestionamento, latência, Wi-Fi e QoS"
summary: "Como diagnosticar redes lentas: saturação de largura de banda, latência, jitter e perda de pacotes, gargalos, incompatibilidades de duplex e de MTU, interferência no Wi-Fi, roaming e cobertura, e QoS para proteger voz e vídeo."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/latency
    title: "Latency (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["latency"]
  - url: https://csrc.nist.gov/glossary/term/jitter
    title: "Jitter (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["jitter"]
  - url: https://www.rfc-editor.org/rfc/rfc2474
    title: "RFC 2474, Definition of the Differentiated Services Field (DS Field)"
    checked: 2026-11-24
    expect: ["differentiated services"]
  - url: https://www.wi-fi.org/discover-wi-fi
    title: "Discover Wi-Fi (Wi-Fi Alliance)"
    checked: 2026-11-24
    expect: ["wi-fi"]
  - url: https://www.rfc-editor.org/rfc/rfc6349
    title: "RFC 6349, Framework for TCP Throughput Testing"
    checked: 2026-12-23
    expect: ["TCP Throughput Testing"]
  - url: https://software.es.net/iperf/invoking.html
    title: "ESnet iperf3 command reference"
    checked: 2026-12-23
    expect: ["reverse", "parallel", "5201"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Backups noturnos saturam link WAN causando jitter em VoIP
Uma agência de design se mudou para um novo escritório. Desde a mudança, as videochamadas travam à tarde, o envio de arquivos grandes para o serviço de armazenamento em nuvem fica muito lento, e os usuários do outro lado do espaço aberto dizem que o Wi-Fi está "inutilizável". O diretor-geral pergunta se eles precisam de um plano de Internet mais rápido. O engenheiro de rede precisa medir antes de comprar e descobrir onde o desempenho está sendo perdido.
:::

## Diagnosticar congestionamento, jitter, perda, latência e QoS

### Os quatro números do desempenho

- **Largura de banda**: capacidade de um link (por exemplo, 500 Mbps).
- **Throughput**: o que você efetivamente obtém, que é sempre menor por causa do overhead, do congestionamento e do comportamento dos protocolos.
- **Latência**: atraso. Medida como tempo de ida e volta com ping; afeta aplicações interativas e o throughput do TCP em longas distâncias.
- **Jitter**: variação da latência; prejudica voz e vídeo.
- **Perda de pacotes**: pacotes perdidos causam retransmissões no TCP e falhas na voz e no vídeo.

### Causas comuns

| Causa | Sintoma | Verificação |
|---|---|---|
| Congestionamento (link saturado) | Lentidão nos horários de pico, descartes nas filas de saída | Utilização da interface e descartes de saída |
| Gargalo | Um segmento lento (um link de 100 Mbps em um caminho de 1 Gbps) | Velocidade de cada salto |
| Incompatibilidade de duplex | Transferências lentas, late collisions | Duplex da interface e erros |
| Incompatibilidade de MTU | Transferências grandes travam, as pequenas funcionam | Ping com don't-fragment e tamanhos grandes |
| Tempestade de broadcast ou loop | Tudo lento, CPU alta nos switches | Contadores de broadcast, spanning tree |
| Interferência no Wi-Fi | Wi-Fi lento e instável | Espectro e utilização de canal |
| Sinal fraco ou banda errada | Taxas de dados baixas longe dos APs | Intensidade do sinal, banda em uso |
| Clientes demais por AP | Lentidão nos horários de pico | Clientes por AP, airtime |
| Clientes "grudados" e roaming | Dispositivos permanecem em um AP distante | Logs de roaming, taxas mínimas de dados |
| Bufferbloat | Picos de latência durante os uploads | Latência sob carga |

### Desempenho do Wi-Fi

- **Interferência**: outras redes Wi-Fi nos mesmos canais (cocanal e canal adjacente), e fontes que não são Wi-Fi (micro-ondas, Bluetooth, algumas câmeras) na faixa de 2,4 GHz.
- **Sinal e SNR**: busque um sinal forte (cerca de -67 dBm ou melhor para aplicações em tempo real) e uma boa relação sinal-ruído.
- **Utilização de canal e airtime**: clientes legados lentos consomem mais airtime.
- **Posicionamento das antenas e densidade de APs**: APs atrás de armários metálicos ou de pilares de concreto deixam zonas mortas.
- **Roaming**: APs com potência configurada alta demais mantêm os clientes conectados a distância; 802.11k, v e r ajudam os clientes a fazer roaming.

### Qualidade de serviço

O **QoS** dá prioridade ao tráfego que precisa dela quando um link está congestionado:

- **Classificação e marcação**: marque os pacotes, por exemplo com valores **DSCP** no cabeçalho IP (Expedited Forwarding, EF = 46, para voz; classes Assured Forwarding para dados de negócio). Na camada 2, valores **CoS** 802.1p nas tags de VLAN.
- **Filas**: filas de prioridade para voz, filas ponderadas para as outras classes.
- **Policiamento e modelagem (shaping)**: limitam o tráfego a uma taxa (o policiamento descarta o excesso; o shaping o armazena em buffer).
- O QoS só funciona onde estiver configurado de ponta a ponta e não cria largura de banda que não existe.

### Testes rápidos para chamados de desempenho

Um conjunto curto de testes separa problemas de rede de problemas de aplicação: faça ping no gateway e em um servidor próximo (latência dentro do site), faça ping em um endereço público (latência até a Internet), rode o iperf3 entre dois dos seus próprios hosts (throughput real no caminho), verifique a utilização e os descartes da interface em cada salto e compare os resultados nos horários tranquilos e nos de pico. Se todos estiverem bons, a lentidão provavelmente está na aplicação ou no servidor.

Para um chamado repetível, registre primeiro o caminho, a janela do teste, o MTU, os sistemas operacionais das pontas e a velocidade esperada do link. Na ponta remota, inicie `iperf3 -s` (a porta padrão do servidor é TCP 5201) e teste a partir do cliente com `iperf3 -c 192.0.2.30 -t 30`; use `iperf3 -c 192.0.2.30 -t 30 -R` para a direção inversa. `iperf3 -c 192.0.2.30 -t 30 -P 4` compara quatro fluxos paralelos com um único fluxo, mas use-o somente se o plano de teste aprovado permitir essa carga. Esses comandos geram tráfego de teste, portanto agende-os em um caminho gerenciado e evite saturar um link de produção. Um resultado simulado de 285 Mbit/s em um circuito de 300 Mbit/s pode ser razoável após o overhead; 72 Mbit/s em uma direção e 286 Mbit/s na outra apontam para uma fila direcional, limitação do host ou assimetria de caminho. A RFC 6349 enfatiza registrar as condições do teste e separar a degradação da rede dos limites das pontas TCP, então um único número de teste de velocidade não basta para culpar a operadora.

Depois, compare latência em horário tranquilo e movimentado, utilização das interfaces, descartes de fila e relatos da aplicação. Se o atraso aumenta somente quando o link de backup fica cheio, limite ou reagende o backup e coloque o tráfego sensível à latência na fila configurada. Se a utilização permanece baixa, mas um AP tem alta ocupação de canal e sinal fraco, investigue airtime, posicionamento e roaming em vez de comprar capacidade WAN. Repita as mesmas medições após a mudança e anexe os valores de antes e depois ao chamado. Mantenha a marcação DSCP dentro da política da organização e confirme que cada salto gerenciado preserva e mapeia a classe como esperado; uma marcação no cliente não garante prioridade de ponta a ponta.

```oca-lab
{
  "id": "netp-l-5-4-perf-terminal",
  "type": "terminal",
  "title": "Diagnosticar latência WAN e sintomas de rota",
  "prompt": "Meça a latência de ida e volta e inspecione o caminho numérico até o gateway de voz. Saídas simuladas; este laboratório no navegador não envia pacotes.",
  "trademark": "Laboratório simulado no navegador alinhado aos tópicos do exame CompTIA Network+ (N10-009). CompTIA e Network+ são marcas registradas da CompTIA, Inc. A OpenCert Academy não é afiliada à CompTIA.",
  "cwd": "/home/netops",
  "tasks": [
    {
      "id": "ping",
      "prompt": "Meça RTT e perda até o gateway de voz 192.0.2.10.",
      "hint": "ping -n -c 4 192.0.2.10",
      "accept": [
        "^ping\\s+-n\\s+-c\\s+4\\s+192\\.0\\.2\\.10\\s*$"
      ],
      "output": "PING 192.0.2.10 (192.0.2.10) 56(84) bytes of data.\\n64 bytes from 192.0.2.10: icmp_seq=1 ttl=63 time=18.2 ms\\n64 bytes from 192.0.2.10: icmp_seq=2 ttl=63 time=61.4 ms\\n64 bytes from 192.0.2.10: icmp_seq=3 ttl=63 time=116.7 ms\\n64 bytes from 192.0.2.10: icmp_seq=4 ttl=63 time=182.1 ms\\n\\n--- 192.0.2.10 ping statistics ---\\n4 packets transmitted, 4 received, 0% packet loss, time 3004ms\\nrtt min/avg/max/mdev = 18.2/94.6/182.1/63.4 ms"
    },
    {
      "id": "trace",
      "prompt": "Trace a rota numérica até 192.0.2.10 com uma sonda por salto.",
      "hint": "traceroute -n -q 1 192.0.2.10",
      "accept": [
        "^traceroute\\s+-n\\s+-q\\s+1\\s+192\\.0\\.2\\.10\\s*$"
      ],
      "output": "traceroute to 192.0.2.10 (192.0.2.10), 30 hops max, 60 byte packets\\n 1  10.10.1.1  1.2 ms\\n 2  198.51.100.1  168.4 ms\\n 3  192.0.2.10  172.0 ms"
    }
  ],
  "hostTitle": "netops@wan-lab:~ - bash (SSH)",
  "promptText": "[netops@wan-lab ~]$",
  "envBadge": "RHEL 9 | CLI simulada somente leitura"
}
```

## Diferencie contenção do tempo de transmissão sem fio de gargalos na WAN

O engenheiro faz medições durante uma semana:

1. **Utilização da WAN**: os gráficos mostram o link de Internet de 300 Mbps em 98 por cento, das 14:00 às 17:00. Os dados de fluxo revelam a causa: o backup em nuvem do servidor de renderização, agendado para as 14:00 após a mudança.
2. **Latência sob carga**:

```
Idle:   ping 1.1.1.1  avg 9 ms   mdev 1 ms
14:30:  ping 1.1.1.1  avg 212 ms mdev 65 ms loss 3 %
```

O `ping` do Linux informa `mdev`, um resumo da variação entre as amostras de ida e volta. É um sintoma útil, mas não é a mesma medição que o jitter RTP no nível da aplicação. As chamadas de vídeo congelam porque os pacotes de voz e vídeo esperam atrás do tráfego de backup.

3. **MTU**: os envios ao provedor de armazenamento travam com arquivos grandes. Um teste com o bit don't-fragment:

```
C:\> ping -f -l 1472 storage.example.net
Packet needs to be fragmented but DF set.
C:\> ping -f -l 1400 storage.example.net
Reply from 203.0.113.50: bytes=1400 time=22ms
```

O link do novo provedor tem MTU menor (PPPoE), e as mensagens ICMP "fragmentation needed" são bloqueadas pelo firewall, o que quebra o path MTU discovery. **Correção**: liberar o tipo ICMP e configurar o ajuste de MSS do TCP (TCP MSS clamping) no firewall.

4. **Lado distante do Wi-Fi**: um levantamento mostra -79 dBm e dois APs do escritório vizinho no mesmo canal de 5 GHz. **Correção**: adicionar um AP, afastar outro de um armário metálico, usar canais de 40 MHz em frequências sem sobreposição e reduzir a potência de transmissão do AP próximo à entrada para melhorar o roaming.
5. **QoS**: o firewall marca a mídia do Teams e do Zoom com DSCP EF e lhe dá uma fila de prioridade no WAN; o backup passa a ser modelado para 150 Mbps durante o expediente e é movido para as 20:00.

Depois das mudanças, a latência da tarde fica abaixo de 25 ms, as chamadas ficam limpas e o diretor mantém o plano atual de Internet.

Compare gráficos atuais com baselines de horários saudáveis.

Uma resposta lenta em um salto intermediário, por si só, não prova impacto de ponta a ponta. Alguns roteadores limitam respostas de TTL expirado; compare os saltos seguintes com a latência e a perda no destino antes de abrir um chamado com a operadora.

:::predict Qual métrica mede a variação no atraso de chegada que prejudica chamadas de voz?
O jitter mede a variação de atraso; valores altos causam áudio picotado.
:::

:::warning Evitar supor que mais banda resolve latência alta de satélite ou rádio
- **Comprar largura de banda antes de medir.** O problema pode ser um job agendado, o MTU ou o Wi-Fi.
- **Medir apenas com a rede ociosa.** Os problemas aparecem sob carga; teste nessa condição.
- **Bloquear todo o ICMP.** O path MTU discovery quebra e as transferências grandes travam.
- **QoS em um único dispositivo.** A prioridade precisa ser aplicada no link congestionado.
- **Potência máxima nos APs.** Os clientes fazem roaming mal. Ajuste a potência com um levantamento.
- **Ignorar clientes legados.** Dispositivos antigos deixam toda a célula lenta.
- **Culpar o Wi-Fi por toda lentidão.** Testes com cabo a partir do mesmo local mostram se o problema está no rádio ou na rede por trás dele. Teste os dois antes de mudar canais ou comprar pontos de acesso.
:::

:::exam-lens Relacionar sintomas de desempenho a congestionamento, filas e QoS
- Distinga largura de banda, throughput, latência, jitter e perda de pacotes, e como cada um afeta as aplicações.
- Identifique congestionamento, gargalos, incompatibilidades de duplex e de MTU, loops e bufferbloat.
- Diagnostique problemas de desempenho sem fio: interferência, sinal, SNR, sobreposição de canais, densidade de clientes, roaming.
- Explique o QoS: classificação, marcação DSCP e CoS, filas, policiamento e shaping.

Pontos principais:

- Meça utilização, latência, jitter e perda, principalmente sob carga.
- Congestionamento e gargalos são as causas mais comuns de lentidão.
- Problemas de MTU fazem transferências grandes travarem; mantenha o path MTU discovery funcionando.
- O desempenho do Wi-Fi depende de sinal, canais, interferência e densidade de clientes.
- O QoS protege o tráfego em tempo real em links congestionados, mas não cria capacidade.
:::
