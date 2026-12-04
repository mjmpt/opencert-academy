---
id: netp-l-5.4
exam: netplus
lang: pt-br
title: "Solução de problemas de desempenho: congestionamento, latência, Wi-Fi e QoS"
summary: "Como diagnosticar redes lentas: saturação de largura de banda, latência, jitter e perda de pacotes, gargalos, incompatibilidades de duplex e de MTU, interferência no Wi-Fi, roaming e cobertura, e QoS para proteger voz e vídeo."
---

## Cenário

Uma agência de design se mudou para um novo escritório. Desde a mudança, as videochamadas travam à tarde, o envio de arquivos grandes para o serviço de armazenamento em nuvem fica muito lento, e os usuários do outro lado do espaço aberto dizem que o Wi-Fi está "inutilizável". O diretor-geral pergunta se eles precisam de um plano de Internet mais rápido. O engenheiro de rede precisa medir antes de comprar e descobrir onde o desempenho está sendo perdido.

## O que você precisa saber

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

## Como funciona na prática

O engenheiro mede durante uma semana:

1. **Utilização do WAN**: os gráficos mostram o link de Internet de 300 Mbps em 98 por cento das vezes entre 14:00 e 17:00. Os dados de fluxo mostram a causa: o backup em nuvem do servidor de renderização, agendado para as 14:00 desde a mudança.
2. **Latência sob carga**:

```
Idle:   ping 1.1.1.1  avg 9 ms   jitter 1 ms
14:30:  ping 1.1.1.1  avg 212 ms jitter 65 ms  loss 3 %
```

As videochamadas travam porque os pacotes de voz e de vídeo esperam atrás do tráfego do backup.

3. **MTU**: os uploads para o serviço de armazenamento travam nos arquivos grandes. Um teste com o bit don't-fragment:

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

## Armadilhas comuns

- **Comprar largura de banda antes de medir.** O problema pode ser um job agendado, o MTU ou o Wi-Fi.
- **Medir apenas com a rede ociosa.** Os problemas aparecem sob carga; teste nessa condição.
- **Bloquear todo o ICMP.** O path MTU discovery quebra e as transferências grandes travam.
- **QoS em um único dispositivo.** A prioridade precisa ser aplicada no link congestionado.
- **Potência máxima nos APs.** Os clientes fazem roaming mal. Ajuste a potência com um levantamento.
- **Ignorar clientes legados.** Dispositivos antigos deixam toda a célula lenta.
- **Culpar o Wi-Fi por toda lentidão.** Testes com cabo a partir do mesmo local mostram se o problema está no rádio ou na rede por trás dele. Teste os dois antes de mudar canais ou comprar pontos de acesso.

## Foco do exame

- Distinga largura de banda, throughput, latência, jitter e perda de pacotes, e como cada um afeta as aplicações.
- Identifique congestionamento, gargalos, incompatibilidades de duplex e de MTU, loops e bufferbloat.
- Diagnostique problemas de desempenho sem fio: interferência, sinal, SNR, sobreposição de canais, densidade de clientes, roaming.
- Explique o QoS: classificação, marcação DSCP e CoS, filas, policiamento e shaping.

## Resumo

- Meça utilização, latência, jitter e perda, principalmente sob carga.
- Congestionamento e gargalos são as causas mais comuns de lentidão.
- Problemas de MTU fazem transferências grandes travarem; mantenha o path MTU discovery funcionando.
- O desempenho do Wi-Fi depende de sinal, canais, interferência e densidade de clientes.
- O QoS protege o tráfego em tempo real em links congestionados, mas não cria capacidade.
