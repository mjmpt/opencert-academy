---
id: ccst-l-5.2
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-5.2
lang: pt-br
title: Captura de pacotes com o Wireshark
summary: Realizar uma captura de pacotes com o Wireshark, aplicar filtros de captura e de exibição e salvar capturas em arquivo para análise.
origin: ai-draft
sources:
- url: https://www.wireshark.org/docs/wsug_html_chunked/ChapterCapture.html
  title: Capturing Live Network Data (Wireshark User Guide)
  checked: 2026-12-09
  expect:
  - Capturing live network data
  - capture engine
  - network interfaces
- url: https://man7.org/linux/man-pages/man8/tcpdump.8.html
  title: tcpdump(8) Linux manual page
  checked: 2026-12-09
  expect:
  - capture file
  - network interface
- url: https://www.rfc-editor.org/rfc/rfc792.txt
  title: Internet Control Message Protocol (RFC 792)
  checked: 2026-12-09
  expect:
  - Internet Control Message Protocol
  - Echo Request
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
Uma sessão de área de trabalho remota trava por exatamente dez segundos a cada hora. As perdas de ping parecem aleatórias e cada reinicialização parece ajudar até o próximo ciclo. A equipe de rede suspeita de retransmissões e resets que os resumos comuns de ping ocultam. A evidência decisiva mora um nível abaixo, nos próprios quadros. O Wireshark grava o tráfego ao vivo de uma interface escolhida, decodifica protocolos e salva a sessão para inspeção. A habilidade de nível básico significa iniciar a captura certa, reproduzir a falha, parar de forma limpa, salvar o arquivo e anotar o host de captura, a interface, os filtros e a janela de tempo para que a evidência continue interpretável.
:::

## O que você precisa saber

### Filtros de captura versus filtros de exibição

Um filtro de captura decide quais pacotes serão gravados. Ele usa a sintaxe Berkeley Packet Filter nas opções de captura do Wireshark e atua antes do armazenamento, reduzindo o tamanho do arquivo e o ruído. Exemplos incluem filtros de endereço de host como host 192.168.20.25, filtros de porta como port 443 e formas compostas ligadas pelos operadores and ou or. Um filtro de captura amplo demais afoga uma interface movimentada em quadros irrelevantes. Um filtro restrito demais pode excluir completamente a conversa com falha. Escolha conforme a falha: host e porta de serviço costumam bastar.

Um filtro de exibição decide quais pacotes já capturados são mostrados após a gravação. Ele usa a sintaxe de exibição do Wireshark, como ip.addr, tcp.port, http.request, dns.flags.response e operadores de comparação. Filtros de exibição são reversíveis e seguros para experimentar durante a análise. Filtros de captura são irreversíveis quando uma classe de pacotes nunca foi gravada. Registre os textos de ambos os filtros no chamado. Quando a falha desaparece durante a captura, os filtros e o horário de início na interface explicam se o teste sequer cobriu o caminho com falha.

O modo promíscuo e o ponto de captura determinam a completude. Uma porta de switch normalmente entrega apenas o tráfego destinado ao host conectado mais broadcasts. Capturar em um host endpoint enxerga com clareza as conversas daquele host. Capturar em um tap de rede ou em uma porta mirror de switch enxerga os fluxos escolhidos de forma mais ampla. A captura sem fio exige suporte a modo monitor para quadros de gerenciamento. Informe honestamente o ponto de captura nas notas. A ausência de uma classe de pacotes em uma captura no endpoint prova pouco sobre outros segmentos.

### Executando uma sessão de captura disciplinada

Selecione a interface correta na tela inicial ou nas opções de captura. O gráfico da interface mostra taxas de pacotes ao vivo, ajudando a confirmar que o adaptador escolhido transporta o tráfego de interesse. Insira um filtro de captura quando a classe da falha for conhecida. Inicie a captura. Reproduza a falha usando a ação original do usuário, de preferência com um assistente marcando o horário do evento. Pare a captura prontamente após o sucesso ou a falha. Capturas longas em interfaces movimentadas crescem rápido e regras de privacidade restringem a retenção, portanto arquivos curtos e direcionados vencem.

Os painéis de lista de pacotes, detalhes do pacote e bytes do pacote decodificam cada quadro por camada de protocolo. A coluna de protocolos na lista de pacotes mostra a pilha de protocolos de cada quadro, como Ethernet, IP, TCP e TLS. As estatísticas de conversas e endpoints resumem hosts e fluxos. A opção Follow TCP stream reconstrói uma conversa selecionada para inspeção de conteúdo dentro dos limites da política. As visões de objetos exportados recuperam arquivos transferidos em protocolos sem criptografia. Nenhuma dessas visões importa até que a captura realmente contenha a janela da falha.

A qualidade da reprodução define o valor probatório. Anote horários de início e término do relógio local, nome do host, interface, endereço IP, texto do filtro, ponto de captura e a ação exata do usuário com marcações de tempo. Sincronize os relógios antes de discutir a ordenação entre duas capturas. Salve com um nome descritivo que inclua data, hora e referência da falha. Armazene o arquivo no local de evidências aprovado, nunca em unidades pessoais não gerenciadas. Capturas de pacotes contêm dados de carga útil e credenciais em protocolos sem criptografia, portanto o manuseio segue a política de privacidade.

### Salvando, reabrindo e lendo o arquivo

Salve as capturas no formato pcapng por padrão durante o trabalho interativo, o que preserva metadados da interface e comentários, ou use pcap quando alguma ferramenta exigir o contêiner mais antigo. Usar File e depois Save As grava a sessão para reabertura posterior sem uma interface ao vivo. As opções de buffer circular rotacionam arquivos de captura para observações longas com limites de tamanho. Condições de parada por tempo decorrido ou contagem de pacotes atendem a testes sem supervisão. O arquivo salvo é o entregável. Uma captura de tela de pacotes parados sem o arquivo subjacente não pode ser refiltrada pelo próximo analista.

Após reabrir, filtros de exibição encontram retransmissões, resets, confirmações duplicadas, respostas de DNS e tempos de handshake. As flags de tcp.analysis marcam visualmente retransmissões e atualizações de janela. O recurso Expert information agrega problemas de protocolo por severidade. Colunas de delta de tempo expõem travamentos entre requisição e resposta. Comparar uma captura com falha a uma captura de linha de base saudável do mesmo host elimina especulações sobre ruído normal de fundo. Linhas de base saudáveis são valiosas no trabalho de suporte e baratas para coletar em períodos calmos.

O tcpdump oferece a mesma disciplina pela linha de comando no Linux e em sistemas semelhantes. Uma captura filtrada no terminal gravada em arquivo e inspecionada depois no Wireshark atende servidores sem interface gráfica. Opções de comando selecionam interface, contagem, limites de tamanho de pacote e arquivo de saída. Regras de privacidade e permissão se aplicam da mesma forma. Seja gráfico ou textual, o método é um só: interface certa, filtro certo, falha reproduzida, parada limpa, arquivo salvo e contexto documentado.

## Como funciona na prática

Capture a abertura de compartilhamento com falha a partir de um host Windows. Filtre no momento da captura para o host do servidor, reproduza a ação de abertura, pare e salve a sessão.

```
Filtro de captura do Wireshark
host 192.168.20.25

Filtros de exibição usados depois de salvar
dns
tcp.port == 445
tcp.analysis.retransmission

Equivalente de captura no terminal Linux
tcpdump -i eth0 -w share-test.pcap host 192.168.20.25
```

O filtro de host limita a gravação à conversa com o servidor de arquivos, mantendo o arquivo utilizável. Os filtros de exibição então isolam consultas de nome, tráfego do serviço de compartilhamento na porta 445 e retransmissões dentro de um único conjunto de evidências salvo. O equivalente em tcpdump produz um arquivo que o Wireshark pode abrir em qualquer lugar. As notas de captura registram interface, horário de início, ação do usuário e nome do arquivo. Um analista posterior pode reabrir, refiltrar e verificar cada afirmação em vez de confiar em um resumo verbal.

| Tipo de filtro ou captura | Quando se aplica | Estilo de sintaxe | Risco |
| --- | --- | --- | --- |
| Filtro de captura | Antes da gravação | Formas BPF como host e port | Restrito demais exclui a falha |
| Filtro de exibição | Após a captura, na tela | Campos e operadores do Wireshark | Nenhum, totalmente reversível |
| Captura no endpoint | No host afetado | Enxerga fluxos do host e broadcasts | Perde tráfego de outros segmentos |
| Captura em mirror ou tap | SPAN de switch ou tap de hardware | Enxerga fluxos escolhidos amplamente | Configuração da porta exige ajuda de engenheiro |

### Planeje uma captura curta em torno da interrupção que ocorre a cada hora

O chamado deve informar qual estação de trabalho sofreu a interrupção, com qual host remoto ela se comunicava, qual interface foi usada, qual ação o usuário realizou e que horas eram no relógio local. Se a estação tiver Wi-Fi, Ethernet da base de conexão e um adaptador VPN, capture na interface que realmente transporta o fluxo da área de trabalho remota. As evidências da rota e da interface ajudam o próximo analista a não interpretar uma captura feita em um adaptador ocioso. O ponto de captura também importa. Uma captura no endpoint pode mostrar as comunicações do host, mas não comprova o que um switch ou outro segmento observou.

Faça uma captura curta em torno do evento conhecido, que ocorre a cada hora. Um filtro de host pode reduzir o tráfego irrelevante, mas só inclua a porta do serviço depois de confirmar o transporte realmente usado pelo aplicativo. Se o filtro for restrito demais, os pacotes necessários para explicar o estabelecimento da conexão ou a resolução de nomes talvez nem sejam registrados. Salve a captura original antes de experimentar filtros de exibição. Os filtros de exibição podem ser alterados depois, pois apenas ocultam pacotes na visualização atual. Um filtro de captura exclui pacotes permanentemente das evidências salvas.

Ao analisar o arquivo, compare o minuto afetado com uma sessão normal da mesma estação de trabalho, se a política permitir. Observe se a demora ocorre antes de uma solicitação, enquanto se aguarda uma resposta ou durante retransmissões repetidas. Anote os horários e sentidos dos pacotes, mas não conclua que houve bloqueio por um firewall apenas com base no silêncio. O outro lado pode não responder a um pacote de diagnóstico, ou o ponto de captura pode não observar o caminho de retorno. Registre o que o arquivo comprova e o que não pode comprovar. As cargas úteis dos pacotes podem conter conteúdo confidencial, então transfira o arquivo para o repositório de evidências aprovado e restrinja o acesso à equipe de suporte que precisa dele.

:::predict Uma sessão de área de trabalho remota engasga por dez segundos no início de cada hora, e um teste curto de ping não mostra perda consistente. Qual plano de captura tem maior probabilidade de preservar evidências úteis sem coletar tráfego irrelevante?
Capture no endpoint afetado durante a janela esperada. Use um filtro de captura por host e porta do serviço somente se ele incluir toda a comunicação. Reproduza a interrupção e salve o arquivo original com os horários e os detalhes da interface. Depois, use filtros de exibição reversíveis para inspecionar retransmissões, reinicializações e temporização. Um resumo de ping sem problemas não descarta uma interrupção no transporte nem um problema na troca de dados do aplicativo.
:::

:::warning Armadilhas comuns
- Iniciar a captura depois que a falha já passou.
- Filtrar de forma tão restrita que a conversa com o host afetado é excluída.
- Salvar apenas uma captura de tela em vez do arquivo de captura.
- Gravar por horas em uma interface movimentada sem rotação ou paradas.
- Compartilhar arquivos de captura fora do fluxo aprovado de tratamento de evidências.
:::

:::exam-lens Foco no exame
- Filtros de captura no estilo BPF decidem a gravação. Filtros de exibição decidem a visualização.
- Selecione a interface que transporta o tráfego da falha.
- Reproduza a ação original durante a janela de captura.
- Salve o arquivo com o contexto documentado.
- O tcpdump produz arquivos portáteis para análise posterior no Wireshark.
:::

## Resumo

- A qualidade da evidência é definida antes do início da análise.
- Reprodutibilidade vale mais do que volume de pacotes.
- O formato de arquivo preserva metadados para reabertura.
- Linhas de base transformam anomalias em desvios comprováveis.
- O tratamento de privacidade se aplica a toda captura.
