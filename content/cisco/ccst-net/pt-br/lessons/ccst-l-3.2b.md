---
id: ccst-l-3.2b
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-3.2
lang: pt-br
title: Diagnóstico de rede sem fio por banda, canal e localização
summary: Diagnostique Wi-Fi por banda, canal, localização e capacidade do cliente, incluindo interferência, roaming e testes comparativos cabeados.
origin: ai-draft
sources:
- url: https://www.wireshark.org/docs/wsug_html_chunked/ChapterCapture.html
  title: Capturing Live Network Data (Wireshark User Guide)
  checked: 2026-12-09
  expect:
  - Capturing live network data
  - capture engine
  - network interfaces
- url: https://www.kernel.org/doc/html/latest/networking/index.html
  title: Networking (Linux Kernel Documentation)
  checked: 2026-12-09
  expect:
  - Networking
  - Ethernet
- url: https://www.rfc-editor.org/rfc/rfc894.txt
  title: Transmission of IP Datagrams over Ethernet Networks (RFC 894)
  checked: 2026-12-09
  expect:
  - Standard for the Transmission of IP Datagrams over Ethernet Networks
  - Ethernet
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
Uma ala clínica relata Wi-Fi perfeito pela manhã e velocidades que despencam à tarde. Os access points nunca reiniciam. As senhas nunca mudam. As barras de sinal parecem idênticas nos dois horários. Localização e interferência contam a história: o forno de micro-ondas na sala da equipe liga ao lado de uma célula de 2.4 GHz, inquilinos vizinhos iniciam streaming noturno em canais sobrepostos e um coletor legado arrasta sua célula para a menor taxa para todos que compartilham o tempo no ar. O diagnóstico sem fio é trabalho de detetive ambiental. Banda, canal, localização, horário e conjunto de clientes formam o conjunto de evidências que separa falhas de rádio de falhas de aplicação.
:::

## O que você precisa saber

### Evidências de banda e canal primeiro

Identifique a banda e o canal em uso antes de debater desempenho. No Windows, `netsh wlan show interfaces` informa a rede conectada, banda, canal, porcentagem de sinal e taxas atuais. No Linux, a saída de `iw dev link` mostra o sinal em dBm, taxa de transmissão e detalhes relacionados à frequência. No macOS, segurar a tecla Option ao abrir o menu de Wi-Fi expõe canal e banda em versões compatíveis. Um cliente preso em 2.4 GHz em um ambiente dual band frequentemente precisa de revisão da preferência de banda ou do direcionamento do access point, porque a banda mais lenta venceu a associação a partir da posição errada na sala.

Larguras de canal trocam taxa de pico por congestionamento. Canais largos de 40 MHz em 2.4 GHz garantem colisões por sobreposição em áreas densas. A seleção automática de canal nos access points pode saltar em horários de pico e confundir a linha do tempo das reclamações. Planos fixos usando os canais não sobrepostos 1, 6 e 11 de 2.4 GHz em muitos domínios regulatórios oferecem comportamento previsível. Planos em 5 GHz usam mais canais com menos sobreposição de vizinhos e alcance mais curto. A banda de 6 GHz adiciona espectro limpo para clientes compatíveis em curto alcance. Registre o plano em vez de admirar um único teste de velocidade ao lado do access point.

A intensidade do sinal em dBm precisa de contexto. Valores em torno de -50 dBm são fortes a curta distância. Valores próximos de -70 dBm são utilizáveis para muitos usos com adaptação de taxa. Valores além de -80 dBm levam a taxas baixas e retransmissões. Piso de ruído e relação sinal-ruído decidem a usabilidade tanto quanto a força bruta. Um sinal forte em um canal saturado ainda entrega baixa vazão. Portanto, a evidência sem fio combina sinal com utilização do canal, contagens de retransmissão e taxa do cliente onde as ferramentas expõem esses dados.

### Padrões de localização, interferência e horário

Percorra a geografia da reclamação. Teste o mesmo dispositivo ao lado do access point, na mesa com falha e em pontos intermediários. Uma falha que acompanha a localização aponta para cobertura, paredes ou interferência local. Uma falha que acompanha o dispositivo entre locais aponta para o rádio do cliente, drivers, perfis ou economia de energia. Uma falha que acompanha o horário aponta para congestionamento, carga de vizinhos, ciclos de eletrodomésticos ou tarefas agendadas. Fornos de micro-ondas vazam energia na banda de 2.4 GHz durante o uso. Áudio Bluetooth e telefones sem fio legados compartilham a vizinhança. Prateleiras metálicas, espelhos, aquários e paredes reforçadas atenuam sinais de maneiras específicas conforme o padrão físico.

O roaming complica histórias baseadas em salas. Clientes modernos se movem entre access points conforme o cenário de sinal muda, às vezes permanecendo presos a uma célula enfraquecida além de seu alcance útil até que as condições forcem a troca. Clientes de voz sofrem cortes durante transições. O band steering pode empurrar clientes compatíveis para células de 5 GHz ou 6 GHz. Configurações de taxa mínima e recursos de justiça de tempo no ar (airtime fairness) protegem as células contra clientes lentos distantes ao custo da cobertura nas bordas. Anotações do chamado devem citar a localização do access point quando conhecida, a banda do cliente e se o deslocamento alterou o sintoma.

Dados de levantamento de vizinhos pertencem a casos crônicos. Varreduras de ocupação de canal a partir de uma ferramenta em notebook mostram redes concorrentes e carregamento de canais. Padrões entre visitas da manhã e da tarde convertem relatos soltos em cronogramas. Posicionar o access point próximo ao centro do teto, longe de dutos metálicos e cantos de sala, supera aumentos de potência que exportam interferência para vizinhos. Antenas direcionais resolvem formatos de corredor e corredor de armazém onde células omnidirecionais desperdiçam energia através das paredes. O planejamento físico de rádio é trabalho de instalações orientado por evidências de rede.

### Linhas de base cabeadas e verificações de capacidade do cliente

Toda investigação sem fio merece uma linha de base cabeada. Conecte o mesmo dispositivo por Ethernet sempre que possível e repita a tarefa com falha. Passou: o caminho sem fio é o responsável pela falha. Falhou de forma idêntica: aplicação, servidor, DNS ou identidade assume o próximo ramo. Testes em ponto de acesso celular fornecem uma segunda linha de base independente para equipes móveis. Linhas de base protegem equipes sem fio de herdar quedas de servidor disfarçadas de reclamações de Wi-Fi, um clássico recorrente da central de atendimento.

A capacidade do cliente limita todo resultado. Um tablet antigo de banda única não consegue usar canais de 5 GHz por mais limpo que esteja o plano. Um dispositivo com um fluxo espacial negocia taxas menores do que um par de três fluxos ao lado dele. Modos de economia de energia em telefones podem atrasar tráfego em segundo plano até a tela despertar. Certificados expirados em redes sem fio corporativas imitam falhas de cobertura enquanto tentativas de associação falham na autenticação. Visualizações de perfil listando redes salvas expõem conexões automáticas na rede errada após viagens. Cada fato de capacidade é barato de registrar e caro de redescobrir por boato.

Os critérios de encerramento espelham o trabalho cabeado. Repita a tarefa original no local e no padrão de horário da falha. Registre banda, canal, sinal, taxa e identidade do access point nas notas. Confirme o roaming ao longo da rota da reclamação onde o movimento importa. Documente alterações no plano de canais, ajustes de direcionamento e correções de perfil do cliente junto ao chamado. Ambientes sem fio mudam conforme vizinhos chegam e aparelhos são movidos, portanto evidências datadas protegem equipes futuras de rediscutir física já resolvida.

## Como funciona na prática

Audite o estado sem fio do tablet da clínica com falha na sala da equipe e, em seguida, repita a tarefa via cabo na mesma sala.

```
Comandos de auditoria no Windows
netsh wlan show interfaces
netsh wlan show profiles

Comandos de auditoria no Linux
iw dev wlan0 link
ip address show

Padrão de referência
Tarefa de Wi-Fi na mesa com falha durante o almoço
Tarefa cabeada na mesma mesa minutos depois
Tarefa de Wi-Fi ao lado do ponto de acesso
```

A saída da interface informa banda, canal, sinal e taxas negociadas para a associação com falha. O histórico de perfis expõe redes candidatas que o cliente pode preferir inesperadamente. O sucesso cabeado na mesma mesa isola as condições de rádio da saúde da aplicação. O sucesso ao lado do access point com falha na mesa localiza cobertura ou interferência. O horário do almoço somado à associação em 2.4 GHz aponta para padrões de eletrodomésticos e congestionamento que justificam revisão do plano de canais. Evidências de localização, horário e banda agora concordam em um único ramo da árvore de falhas.

| Item de evidência | Sinal favorável | Sinal de falha | Próxima ação |
| --- | --- | --- | --- |
| Banda e canal | Canal limpo de 5 GHz em uso | Sobreposição congestionada em 2.4 GHz | Planejar canais ou direcionar banda |
| Sinal e taxa | Sinal forte na taxa esperada | Sinal fraco em taxa baixa | Revisão de posicionamento ou roaming |
| Padrão de localização | Funciona em várias mesas | Falha em apenas uma mesa | Interferência local ou atenuação |
| Padrão de horário | Estável ao longo das horas | Desaba no almoço | Congestionamento ou ciclo de aparelho |
| Linha de base cabeada | Mesma tarefa passa no cabo | Mesma tarefa falha no cabo | Sair do sem fio, testar caminho do serviço |

:::predict Evidência: o Wi-Fi da clínica falha no horário do almoço em uma mesa, o tablet informa 2.4 GHz e a mesma tarefa funciona por Ethernet nessa mesa. Que evidências devem ser coletadas na próxima visita?
Registre a banda do cliente, o canal, o sinal, a taxa negociada, a identificação do ponto de acesso, se disponível, o local exato da mesa e o horário. Repita a mesma tarefa na mesa e ao lado do ponto de acesso durante o almoço. O teste cabeado separa o serviço do caminho sem fio, enquanto os padrões de local e horário ajudam a diferenciar cobertura fraca de congestionamento ou interferência local. Mantenha as medições juntas antes de alterar o plano de canais.
:::
```oca-lab
{
  "id": "ccst-32b-wireless-evidence-v1",
  "type": "branch",
  "title": "Compare o caminho sem fio da clínica",
  "start": "baseline",
  "nodes": {
    "baseline": {
      "prompt": "Um tablet da clínica falha na mesma tarefa pelo Wi-Fi no horário do almoço, mas funciona por Ethernet na mesa. Qual deve ser a primeira conclusão do técnico?",
      "choices": [
        {
          "label": "A causa foi confirmada como sendo o servidor do aplicativo.",
          "verdict": "avoid",
          "outcome": "As evidências indicam que não se trata de uma falha geral do serviço.",
          "explain": "A mesma tarefa funciona pela conexão cabeada."
        },
        {
          "label": "O caminho sem fio é a principal área suspeita. Registre evidências de rádio e do local.",
          "verdict": "best",
          "outcome": "As próximas verificações se concentram no caminho de acesso afetado.",
          "explain": "O resultado cabeado demonstra que a tarefa pode funcionar naquele horário.",
          "next": "measure"
        }
      ]
    },
    "measure": {
      "prompt": "O tablet está em 2.4 GHz em uma mesa, e a falha ocorre no horário do almoço. Qual comparação acrescenta evidências mais úteis?",
      "choices": [
        {
          "label": "Registre banda, canal, sinal, taxa, local e horário. Depois, repita o teste nas proximidades.",
          "verdict": "best",
          "outcome": "As anotações ajudam a separar efeitos do local dos padrões de horário.",
          "explain": "Uma comparação controlada contextualiza as medições de rádio."
        },
        {
          "label": "Altere os canais imediatamente e use a quantidade de reclamações seguintes como referência.",
          "verdict": "avoid",
          "outcome": "A relação entre causa e efeito continua indefinida.",
          "explain": "Uma alteração sem um valor de referência registrado não explica o padrão."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Julgar o Wi-Fi apenas pelas barras de sinal.
- Testar somente ao lado do access point e declarar a célula saudável.
- Ignorar limites de banda do cliente e capacidades de fluxo único.
- Alterar canais diariamente sem evidências datadas.
- Culpar aplicações antes de existirem resultados da linha de base cabeada.
:::

:::exam-lens Foco no exame
- Banda, canal, sinal, taxa, localização e horário formam a evidência sem fio.
- 2.4 GHz oferece alcance com exposição a sobreposição e interferência.
- 5 GHz e 6 GHz oferecem capacidade em alcance mais curto.
- Clientes fazem roaming e permanecem presos de maneiras que moldam os sintomas.
- Linhas de base cabeadas isolam falhas de rádio de forma decisiva.
:::

## Resumo

- Percorra a geografia e os horários durante visitas sem fio.
- Canais vizinhos ocupados explicam padrões por horário.
- Verificações de capacidade limitam expectativas por dispositivo.
- O encerramento repete a tarefa no local e horário da falha.
- Levantamentos datados protegem investigações futuras.
