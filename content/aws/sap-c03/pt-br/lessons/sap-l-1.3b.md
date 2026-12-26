---
id: sap-l-1.3b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-1.3
lang: pt-br
title: 'Dados híbridos e posicionamento de cargas: Storage Gateway, DataSync e operação na borda'
summary: O File Gateway mantém a velocidade local com a durabilidade do S3 por cache. O agendamento e o throttling do DataSync tornam links restritos
  utilizáveis para movimentação em massa. O processamento deve ir até os dados, e não os dados até o processamento. O posicionamento na borda
  troca elasticidade por latência e autonomia. O tamanho do cache e o atraso de upload são as métricas de experiência do usuário em projetos com
  gateway.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/storagegateway/latest/userguide/Welcome.html
  title: AWS Storage Gateway (AWS)
  checked: 2026-12-10
  expect:
  - storage gateway
- url: https://docs.aws.amazon.com/datasync/latest/userguide/what-is-datasync.html
  title: What is AWS DataSync (AWS)
  checked: 2026-12-10
  expect:
  - datasync
- url: https://docs.aws.amazon.com/fsx/latest/WindowsGuide/Welcome.html
  title: Amazon FSx for Windows File Server (AWS)
  checked: 2026-12-10
  expect:
  - fsx for windows
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
  title: Understanding and managing Amazon S3 storage classes (AWS)
  checked: 2026-12-10
  expect:
  - storage class
- url: https://docs.aws.amazon.com/outposts/latest/userguide/what-is-outposts.html
  title: What is AWS Outposts (AWS)
  checked: 2026-12-10
  expect:
  - outposts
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
Um arquivo de mídia guarda 400 TB de vídeo no local com uma pequena equipe local. Editores no estúdio precisam de acesso rápido a arquivos recentes, o financeiro quer o arquivo protegido fora do local, e um produtor quer processar filmagens novas com transcodificação em nuvem. O link de rede fica ocupado durante o dia e calmo à noite. Você precisa de escolhas de posicionamento para dados existentes, dados novos e processamento que respeitem a velocidade de acesso e a capacidade do link.
:::

## O que você precisa saber

### Storage Gateway para acesso local com durabilidade em nuvem

O AWS Storage Gateway conecta aplicativos no local ao armazenamento da AWS por interfaces padrão de arquivo, volume e fita. O File Gateway apresenta compartilhamentos NFS ou SMB sustentados pelo Amazon S3, mantém em cache localmente os arquivos lidos com frequência e envia dados novos de forma assíncrona, o que atende editores que precisam de latência local com durabilidade em nuvem. O Volume Gateway apresenta armazenamento em bloco sustentado por snapshots no S3, no modo em cache para dados acessados com frequência ou no modo armazenado, em que a cópia primária fica local e snapshots a protegem na nuvem. O Tape Gateway apresenta uma biblioteca de fitas virtual sustentada por classes de armazenamento do Amazon S3 Glacier para políticas de retenção de arquivo que esperam tratamento no estilo fita.

O gateway é uma decisão de cache e replicação, e não capacidade mágica. O tamanho do cache local determina quanto do conjunto de trabalho mantém a velocidade local. A largura de banda de upload e o agendamento determinam a rapidez com que dados novos chegam ao S3, e o upload assíncrono significa que a cópia em nuvem atrasa em relação à gravação local. Os aplicativos devem ser testados contra o comportamento de latência de falhas de cache. Onde a carga é um servidor de arquivos Windows com necessidades de SMB e integração com o Active Directory, o Amazon FSx oferece uma rota de arquivo gerenciada que também se integra a serviços da AWS para backup no S3 e snapshots do FSx. Escolher entre eles por protocolo, integração de identidade e requisito de durabilidade de dados é a habilidade de projeto que o exame testa.

### DataSync para movimentação de dados agendada e contínua

O AWS DataSync move dados entre armazenamento no local, Amazon S3, Amazon EFS e Amazon FSx, localmente, pela internet ou pelo Direct Connect. Ele cuida de agendamento, throttling de largura de banda, verificação de integridade e criptografia em trânsito, e pode sincronizar em um cronograma ou continuamente para conjuntos de dados ativos. Para o arquivo de mídia, as noites são a janela de transferência: o DataSync pode mover as filmagens do dia para o S3 quando o link está calmo, aplicar throttling para proteger o tráfego diurno e verificar os objetos copiados, para que uma transferência parcial seja detectada em vez de descoberta durante uma restauração.

O posicionamento do DataSync combina com uma regra clara de fonte da verdade. Se os editores continuarem gravando localmente enquanto uma sincronização roda, o DataSync reconcilia os arquivos alterados na próxima execução, mas aplicativos que precisam de consistência imediata entre locais precisam de um projeto de sistema de arquivos compartilhado, e não de um trabalho de sincronização. A gravidade dos dados também importa: uma vez que o arquivo está no S3, o processamento em nuvem como transcodificação e marcação por IA lê localmente na AWS e evita mover petabytes de volta pelo link para processamento. O erro caro é mover repetidamente dados grandes por um link restrito para um processamento que poderia acontecer ao lado dos dados na nuvem.

### Operação na borda onde o processamento local deve continuar

Algumas cargas pertencem à borda porque precisam rodar sem a WAN, porque os orçamentos de latência são físicos, ou porque os dados são gerados mais rápido do que podem ser enviados. O AWS Outposts coloca infraestrutura da AWS e serviços gerenciados na sua instalação, operados pela AWS, para cargas que precisam de operação local com um plano de controle em nuvem. AWS Local Zones e Wavelength aproximam a presença da AWS de usuários em bordas metropolitanas e de operadoras, o que é uma decisão de posicionamento para aplicativos sensíveis à latência, e não uma decisão de armazenamento. Dispositivos Snow, onde disponíveis, transportam fisicamente grandes conjuntos de dados quando a transferência por rede é inviável, e a orientação atual da AWS direciona clientes novos para o DataSync para transferências online e para o Data Transfer Terminal para transferência física segura, então a disponibilidade deve ser confirmada antes que um projeto dependa de um dispositivo.

Projetos de borda ainda precisam de disciplina de nuvem. Sistemas locais precisam de correção, envio de logs quando o link retorna, backup local antes da replicação e identidade que possa autenticar operadores durante uma interrupção sem uma ida à nuvem para cada ação. A capacidade na borda é finita e encomendada com antecedência, diferente da elasticidade em nuvem, então o projeto declara o que degrada primeiro quando a demanda local excede a capacidade local. O exame espera essa honestidade: o posicionamento na borda compra latência e autonomia ao preço do gerenciamento de capacidade e do alcance operacional.

## Como funciona na prática

Coloque os compartilhamentos de edição no File Gateway com um cache dimensionado para os projetos ativos e agende o DataSync para a janela de transferência do arquivo. O bloco de comandos lista tarefas do DataSync para que o cronograma de transferência possa ser auditado.

```bash
aws datasync list-tasks --region us-east-1
aws datasync describe-task --task-arn arn:aws:datasync:us-east-1:111122223333:task/task-0123456789abcdef0 --region us-east-1
```

Passo 1: classifique os dados pelo padrão de acesso. Edições ativas ficam locais pelo cache do file gateway. Projetos concluídos vão para o S3 por execuções agendadas do DataSync. Mestres frios transitam por regras de ciclo de vida do S3 para classes de armazenamento de acesso infrequente após a janela de retenção.

Passo 2: dimensione o cache do gateway pelo conjunto de trabalho medido, e não pelo tamanho total do arquivo. Alarme sobre taxas de falha de cache e atraso de upload, porque os editores vivenciam esses dois números como velocidade do aplicativo.

Passo 3: execute a transcodificação na AWS ao lado da cópia no S3. Envie de volta pelo link apenas derivados concluídos, o que protege a largura de banda diurna e evita pagar custo de transferência para dados intermediários.

Passo 4: teste os comportamentos de falha. Desconecte a WAN durante uma sessão de edição e confirme que a edição local continua. Restaure uma pasta de projeto excluída a partir da cópia no S3 e cronometre a operação. Confirme o que a equipe opera durante uma interrupção e o que aguarda a recuperação do link.

### Comparação

| Padrão | Use quando | Limite principal a planejar |
| --- | --- | --- |
| Cache do File Gateway | Acesso local a arquivos com durabilidade do S3 atrás dele | O tamanho do cache e o atraso de upload moldam a experiência do usuário |
| Volume Gateway | A semântica de armazenamento em bloco deve permanecer no local | A proteção por snapshot para a nuvem é assíncrona |
| DataSync agendado | A movimentação em massa cabe em uma janela calma | Sem consistência imediata entre locais |
| Processamento em nuvem ao lado do S3 | Dados grandes atravessariam o link repetidamente de outro modo | O tráfego de saída e o retorno de derivados ainda custam |
| Outposts ou posicionamento na borda | A operação local deve sobreviver à perda da WAN | Capacidade local finita encomendada com antecedência |

### Análise guiada: alinhe o cronograma de transferência ao conjunto de trabalho dos editores

O arquivo de 400 TB não tem um único padrão de acesso. Os editores abrem repetidamente um conjunto ativo relativamente pequeno, enquanto os projetos concluídos precisam de proteção durável fora do local e as novas filmagens exigem transcodificação com uso intenso de processamento. Meça o conjunto de trabalho ativo e as falhas atuais de cache antes de dimensionar o cache do File Gateway. Escolher o tamanho do cache com base no arquivo inteiro seria desperdício; um cache pequeno demais faria os editores aguardarem a recuperação dos arquivos. Agende a transferência em massa pelo DataSync para o período tranquilo da noite e analise a conclusão das tarefas e os erros de transferência antes de marcar a cópia como concluída. Mantenha a cópia no S3 e a política de ciclo de vida como caminho de arquivamento durável. Processe as novas filmagens junto dessa cópia na AWS para que a mídia intermediária não atravesse o link congestionado durante o dia. Retorne ao estúdio somente os derivados aprovados e inclua essa transferência de saída na estimativa. Durante a validação, desconecte a WAN em um ensaio controlado e observe quais arquivos em cache continuam disponíveis. Depois, restaure da cópia na nuvem um projeto concluído que tenha sido excluído. O chamado só estará atendido quando houver evidências de acesso local, proteção fora do local e capacidade de processamento.

:::predict Os editores do estúdio relatam falhas de cache nos projetos atuais enquanto o link diurno está saturado, e a equipe financeira exige uma cópia externa do arquivo de 400 TB. Qual plano de posicionamento e transferência atende às necessidades?
Mantenha o conjunto de trabalho ativo medido em um cache do File Gateway dimensionado corretamente, agende a transferência em massa pelo DataSync para o S3 durante o período tranquilo da noite e faça a transcodificação junto da cópia no S3, na AWS. Verifique o comportamento das falhas de cache e do atraso de envio, a conclusão das tarefas, as evidências de restauração e o custo de devolver os derivados finalizados.
:::

:::warning Armadilhas comuns
- Partir do princípio de que um file gateway torna a cópia em nuvem síncrona, quando uploads e o comportamento de cache são assíncronos.
- Agendar transferências em massa no horário comercial em um link ocupado sem throttling.
- Mover dados brutos para a nuvem para processamento e depois mover intermediários de volta, em vez de processar ao lado dos dados.
- Projetar operação na borda sem comportamento local de autenticação, correção ou logging para períodos de interrupção.
- Encomendar dispositivos de transferência física sem confirmar a disponibilidade atual para clientes novos.
:::

:::exam-lens Foco do exame
- Associe o tipo de gateway ao protocolo e às necessidades de durabilidade, e dimensione caches pelo conjunto de trabalho.
- Use agendamentos e throttling do DataSync para respeitar links restritos e verificar transferências.
- Posicione o processamento ao lado da maior cópia de dados para evitar movimentação repetida em rede ampla.
- Declare explicitamente a capacidade na borda, a ordem de degradação e o comportamento durante interrupções.
- Confirme a disponibilidade atual antes de depender de dispositivos de transferência física.
:::

## Resumo

- O File Gateway mantém a velocidade local com a durabilidade do S3 por cache.
- O agendamento e o throttling do DataSync tornam links restritos utilizáveis para movimentação em massa.
- O processamento deve ir até os dados, e não os dados até o processamento.
- O posicionamento na borda troca elasticidade por latência e autonomia.
- O tamanho do cache e o atraso de upload são as métricas de experiência do usuário em projetos com gateway.
