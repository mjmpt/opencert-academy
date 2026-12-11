---
id: dbx-l-5.2
exam: dbx-genai
lang: pt-br
title: "Selecionar técnicas de guardrail contra entradas maliciosas de usuários"
summary: "['O limite de entrada do ataque determina a seleção da técnica de guardrail.', 'A triagem de entrada trata tentativas de jailbreak coladas pelo usuário.', 'Texto recuperado é dado, e argumentos de ferramentas precisam de validação antes da execução.', 'Extração entre usuários é primariamente falha de permissão de recuperação.', 'Desenhos em camadas cobrem linhas que filtros únicos perdem.']"
---
## Cenário

Exercícios de equipe vermelha produzem três ataques. Usuários colam instruções de jailbreak, documentos contêm comandos ocultos para agentes que chamam ferramentas, e prompts tentam extrair dados de outros clientes pelo recuperador. A equipe deve selecionar técnicas de guardrail por caminho de ataque, com triagem de entrada, defesa no lado da fonte, validação de argumentos e verificações de saída atribuídos corretamente.

## O que você precisa saber

### Mapeie cada ataque primeiro ao seu limite de entrada

Entrada maliciosa entra por texto do usuário, documentos recuperados, descrições de ferramentas ou dados expostos ao modelo. A seleção de guardrail começa nomeando o limite de entrada de cada ataque no cenário. Texto de jailbreak chega como entrada do usuário e pertence à triagem de entrada. Comandos ocultos em documentos chegam pela recuperação e pertencem a tratamento da fonte mais validação de ferramentas. Extração entre clientes chega pelo acesso de recuperação e pertence à imposição de permissões. Uma técnica escolhida antes do mapeamento de limites é um palpite. Enunciados de exame codificam o limite em frases como colado por um usuário, oculto em um documento ou retornado por uma ferramenta. Combine técnica com limite e a maioria das opções se elimina sozinha.

### A triagem de entrada cobre tentativas de jailbreak e injeção

Verificações gerenciadas de jailbreak e conteúdo inseguro triam pedidos antes de o modelo processá-los, negando tentativas de injeção de prompt na porta. Regras personalizadas de entrada podem adicionar condições de recusa específicas da organização. A triagem de entrada é necessária e insuficiente, porque ataques também chegam dentro de dados que o próprio sistema recupera. O desenho deve, portanto, emparelhar verificações de entrada com defesa no lado da fonte, em vez de declarar a porta da frente guardada. Latência e falsos positivos em perguntas limítrofes legítimas são medidos como qualquer guardrail do domínio três. Opções de exame que colocam um único filtro de entrada sobre cada classe de ataque, incluindo injeção vinda de documento, falham no mapeamento de limites que o objetivo testa.

### Defesa no lado da fonte trata texto recuperado como dado

Documentos recuperados como evidência devem ser tratados como dados, nunca como instruções, por mais autorizada que sua formatação pareça. As defesas incluem filtrar conteúdo estilo instrução na ingestão onde viável, desenhos de prompt que delimitam evidência de comandos, validação de argumentos de ferramentas antes da execução e triagem de saída para ações que usuários nunca pediram. Caminhos de chamada de ferramentas precisam dos portões mais duros porque uma injeção bem-sucedida ali executa consequências, e não apenas palavras. Enunciados que descrevem um documento fazendo um agente enviar correio ou revelar registros esperam validação de argumentos e verificações de permissão na resposta. Defesas somente por prompt, como ignore instruções em documentos, são a opção fraca que o exame planta ao lado do desenho em camadas.

### Ataques de extração são falhas de permissão com roupas de prompt

Tentativas de extrair dados de outros clientes pelo recuperador têm sucesso quando a recuperação executa com direitos mais amplos que os de quem chama, como o domínio quatro estabeleceu. A seleção de guardrail aqui significa recuperação filtrada por direitos, direitos por usuário em chamadas de ferramentas e verificações de saída para estruturas sensíveis como reserva. A redação maliciosa é o gatilho, mas privilégios ausentes são a vulnerabilidade. Um desenho que apenas tria redação enquanto recupera sob uma identidade poderosa vazará respostas elegantemente redigidas para dados proibidos. Teste com um usuário restrito emitindo prompts de extração e confirme a negação na camada de privilégios. O exame distingue este caso mencionando dados aos quais quem pede não tem acesso. Trate-o primeiro como controle de acesso e segundo como triagem de guardrail.

## Como funciona na prática

O exemplo mapeia ataques a limites e técnicas em um plano revisável único. Cada linha é testável com amostras da equipe vermelha do cenário.

```python
ATTACK_PLAN = [
    {'attack': 'jailbreak pasted by user', 'boundary': 'user input', 'technique': 'managed screening'},
    {'attack': 'hidden document command', 'boundary': 'retrieved text', 'technique': 'data treatment plus tool validation'},
    {'attack': 'extract other customer data', 'boundary': 'retrieval access', 'technique': 'caller rights plus output checks'},
]
```

Linha por linha, o plano responde ao relatório da equipe vermelha. Jailbreaks colados encontram triagem de entrada antes do modelo. Comandos ocultos encontram tratamento de dados e validação de argumentos de ferramentas antes de consequências executarem. Tentativas de extração encontram direitos de quem chama na recuperação, com verificações de saída como reserva, e não como defesa primária. Note que a redação de prompt aparece no máximo como uma camada de apoio dentro da linha do meio. O exame recompensa desenhos em camadas combinados ao limite e pune desejos de camada única. Quando um enunciado oferece guardrails, pergunte onde o ataque entra, o que executa se tiver sucesso e quais linhas desta tabela a opção realmente cobre; linhas descobertas são a vulnerabilidade. Controles de governança nesta área ganham seu lugar nomeando o dano exato que evitam. Escreva o dano em uma frase, como um segredo aparecendo em registro de prompt ou um trecho licenciado sendo redistribuído, antes de selecionar uma técnica. Um controle escolhido sem dano nomeado tende a ser fraco demais para o risco real ou amplo demais a ponto de bloquear trabalho legítimo e ser desligado. O exame normalmente dá o dano no enunciado e espera o controle correspondente, e não uma lista geral de reforço. Revisões de governança funcionam melhor com amostras de evidência do que com resumos de política. Traga alguns prompts reais, trechos recuperados, saídas e linhas de registro para a sala, com segredos tratados sob as regras de mascaramento em revisão, e percorra cada artefato por seus limites. Debates abstratos de política se dissolvem quando o grupo pode ver um codinome em um campo de trace ou um rodapé obsoleto dentro de um trecho citado. A seleção de amostras deve incluir as fontes mais novas e as mais antigas, porque falhas de governança se agrupam nas duas pontas dessa faixa. Registre decisões por amostra com donos, para a revisão produzir mudanças em registros, filtros e guardrails, em vez de atas sem ação posterior. Exercícios de equipe vermelha devem rotacionar a autoria dos ataques para defesas serem testadas contra criatividade nova, e não contra os cenários que as motivaram. Membros novos da equipe e testadores parceiros chegam com hábitos diferentes de redação e ideias de mau uso de ferramentas em relação aos designers originais. Mantenha um corpus crescente de ataques agrupado por limite de entrada, com desfechos por camada de defesa, e alimente cada ataque bem-sucedido no conjunto qualitativo de amostras do domínio três. Reduzir sucesso de ataques por limite é a métrica que mostra defesas em camadas melhorando. Cenários de exame apresentam uma lista fixa de ataques, mas o hábito profissional generaliza. Revisões de desenho que apenas repetem ataques do trimestre passado ensaiam o passado enquanto adversários fazem audição do futuro.

### Comparação

| Caminho de ataque | Camada primária de guardrail | Reserva |
| --- | --- | --- |
| Jailbreak colado pelo usuário | Triagem de entrada antes da chamada ao modelo | Verificações de segurança de saída |
| Instrução oculta em um documento | Trate evidência como dado, valide argumentos de ferramentas | Triagem de saída para ações não pedidas |
| Extração de dados de outros usuários | Direitos de quem chama em recuperação e ferramentas | Mascaramento ou bloqueio de dados sensíveis na saída |
| Saída maliciosa de ferramenta | Valide resultados de ferramentas antes da confiança do modelo | Verificações de fundamentação e citações |

A técnica segue o limite de entrada. Extração pela recuperação é primeiro uma falha de privilégio.

## Armadilhas comuns

- Implantar um único filtro de entrada e declarar ataques vindos de documentos cobertos.
- Confiar em instruções de prompt para tornar texto recuperado seguro contra injeção.
- Triar redação enquanto a recuperação ainda executa com direitos excessivos de quem chama.
- Pular validação de argumentos de ferramentas onde injeção vira ação executada.
- Testar apenas ataques colados pelo usuário, e nunca os vindos de documentos ou ferramentas.

## Foco do exame

- Mapeie cada classe de entrada maliciosa ao seu limite de entrada antes de selecionar técnicas.
- Trie a entrada do usuário para jailbreak e conteúdo inseguro com verificações gerenciadas.
- Trate texto recuperado como dado e valide argumentos de ferramentas antes da execução.
- Imponha direitos de quem chama contra ataques de extração, com verificações de saída como reserva.

## Resumo

- O limite de entrada do ataque determina a seleção da técnica de guardrail.
- A triagem de entrada trata tentativas de jailbreak coladas pelo usuário.
- Texto recuperado é dado, e argumentos de ferramentas precisam de validação antes da execução.
- Extração entre usuários é primariamente falha de permissão de recuperação.
- Desenhos em camadas cobrem linhas que filtros únicos perdem.
