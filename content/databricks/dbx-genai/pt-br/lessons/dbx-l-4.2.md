---
id: dbx-l-4.2
exam: dbx-genai
lang: pt-br
title: "Controlar acesso a recursos a partir de endpoints de Model Serving"
summary: "['Permissão de consulta ao endpoint controla quem pode invocar a aplicação.', 'Recursos a jusante impõem seus próprios privilégios por identidade.', 'Uma única identidade túnel poderosa vaza evidência restrita.', 'Credenciais pertencem a tratamento de segredos, nunca a literais em código.', 'Testes de negação com chamadores restritos provam o desenho.']"
---
## Cenário

Uma aplicação RAG servida recupera trechos de manuais, chama funções Unity Catalog e lê prompts de um local governado. A implantação inicial deixa cada chamador usar a identidade do endpoint diretamente, então um usuário que não pode abrir um manual restrito ainda recebe seus trechos pela cadeia. O engenheiro deve controlar acesso ao endpoint e a recursos a jusante separadamente, com direitos de quem chama preservados de ponta a ponta.

## O que você precisa saber

### Permissão de endpoint é o primeiro portão

Endpoints de Model Serving carregam permissões que decidem quem pode consultar o endpoint e quem pode gerenciá-lo. Conceder permissão de consulta é o ato deliberado que permite a uma pessoa ou a um principal de serviço invocar a aplicação. Direitos de nível manage pertencem a um pequeno conjunto de operadores, porque gerenciar um endpoint pode rerrotear ou substituir o que chamadores recebem. A orientação de gateway faz o mesmo ponto para endpoints com guardrails: restrinja criação e direitos manage e conceda a outros usuários apenas permissão de consulta em endpoints aprovados. Enunciados de exame que descrevem qualquer pessoa no espaço de trabalho chamando um endpoint sensível descrevem um primeiro portão ausente, e a correção começa com permissões de consulta ao endpoint.

### O acesso a jusante precisa de sua própria decisão de identidade

Dentro da cadeia, recuperação lê tabelas e índices, chamadas de ferramentas executam funções governadas e carregamento de prompt lê artefatos governados. Cada recurso a jusante impõe seus próprios privilégios, então o desenho deve declarar sob direitos de quem a cadeia executa para cada chamada. Executar tudo sob uma identidade poderosa de endpoint colapsa essas verificações em um único túnel permissivo e cria o vazamento do cenário. Executar sob a identidade de quem chama, ou sob um principal de serviço estreitamente delimitado por recurso, preserva as permissões de origem. O hábito avaliado é nomear a identidade por chamada a jusante e testar com um chamador restrito. Instruções de prompt sobre confidencialidade não podem substituir privilégios ausentes.

### Segredos e credenciais ficam fora do código da aplicação

Artefatos que chamam modelos externos ou APIs de terceiros precisam de credenciais. Esses valores pertencem a tratamento governado de segredos e integrações de plataforma, referenciados pela configuração de serviço, nunca como literais em código de notebook ou artefatos de modelo que viajam entre ambientes. Um literal vazado em um modelo registrado é copiado com cada versão. O desenho declara onde cada credencial vive, qual identidade pode lê-la e como ela rotaciona. Enunciados que mostram uma chave colada em uma célula de cadeia testam esta disciplina ao lado de permissões de endpoint. Opções corretas referenciam armazenamento de segredos e identidades delimitadas, em vez de embutir valores em código.

### O controle de acesso é testado com casos negativos

O desenho de permissões é provado por casos de negação: uma consulta de usuário restrito que deve recusar trechos restritos, um chamador sem permissão de consulta que deve falhar no endpoint e uma chamada de ferramenta fora dos direitos de quem chama que deve ser bloqueada. Testes positivos sozinhos provam apenas que o caminho feliz funciona para o desenvolvedor que detém cada privilégio. Mantenha casos negativos no conjunto de avaliação com a mesma permanência que casos de qualidade. No exame, opções que concedem direitos amplos de manage ou consulta por conveniência, ou que compartilham uma única identidade poderosa em toda parte, falham no raciocínio de caso negativo. Privilégio mínimo por endpoint e por recurso é a postura esperada.

## Como funciona na prática

O exemplo lista as decisões de acesso que um desenho de serviço deve declarar por recurso. A lista é um artefato de revisão: cada linha precisa de uma identidade e de um teste de negação.

```python
ACCESS_PLAN = [
    {'resource': 'serving endpoint', 'identity': 'approved callers', 'right': 'query only'},
    {'resource': 'manual index', 'identity': 'caller rights', 'right': 'read permitted passages'},
    {'resource': 'catalog functions', 'identity': 'caller rights', 'right': 'execute permitted functions'},
    {'resource': 'external api key', 'identity': 'secret store', 'right': 'referenced, never literal'},
]
```

Leia o plano contra o cenário de vazamento. A linha do endpoint sozinha não teria corrigido nada, porque chamadores aprovados ainda carregavam uma identidade túnel para a recuperação. As linhas de índice e função preservam direitos de quem chama a jusante, que é onde o manual restrito vazou. A linha de segredo evita uma classe de incidente inteiramente diferente. Em uma revisão de desenho, percorra cada linha com um usuário de teste restrito e registre a negação observada. Questões de exame comprimem esse percurso em uma cláusula, como um usuário vendo trechos que não pode abrir diretamente. Essa cláusula significa que a identidade a jusante está errada, e a correção é direitos de quem chama por recurso mais disciplina de consulta ao endpoint. Um artefato de implantação é reproduzível apenas quanto a sua dependência menos visível. Liste modelo, modelo de embedding, índice ou tabela, prompt e cada versão de pacote antes de chamar uma montagem de terminada. Quando um endpoint de serviço se comporta mal, essa lista diz qual camada testar primeiro e para o erro comum de reconstruir a cadeia enquanto a falha real está em um índice desatualizado. Guarde a lista com a versão do modelo, e não em uma mensagem de chat. Revisões de implantação devem ensaiar as operações tediosas antes do lançamento empolgante. Teste rollback da versão do modelo, do alias de prompt e do vínculo de índice separadamente e depois teste reverter o conjunto coerente junto. Confirme que registros da versão anterior permanecem consultáveis após rollback, porque análise de incidentes precisa dos dois lados do limite. Verifique que permissões ainda negam usuários restritos no caminho revertido, pois concessões emergenciais de acesso feitas durante o lançamento têm hábito de virar permanentes. Uma equipe que ensaiou esses movimentos restaura o serviço em minutos. Uma equipe que os ensaia pela primeira vez durante um incidente visível a executivos os aprenderá a preço cheio. Revisões de permissão devem incluir explicitamente o caminho break glass. Acesso emergencial de operador a endpoints e recursos às vezes é necessário durante incidentes, então o desenho declara quem pode conceder direitos temporários, por quanto tempo e como a concessão temporária é registrada e revogada. Caminhos emergenciais não declarados viram concessões amplas permanentes feitas sob estresse e esquecidas na recuperação. Emparelhe a concessão temporária com expiração e uma entrada de auditoria e depois teste se a concessão expirada realmente para de funcionar. Cenários de exame ocasionalmente escondem privilégios excessivos permanentes atrás de urgência de incidente. A resposta disciplinada permite concessões temporárias com limite de tempo e registro, mantendo direitos permanentes estreitos para endpoints, índices, funções e referências de segredos em operação normal.

### Comparação

| Recurso | Escolha de identidade | Teste de negação que o prova |
| --- | --- | --- |
| Endpoint de serviço | Chamadores aprovados detêm apenas consulta | Chamador não autorizado falha no endpoint |
| Índice vetorial e tabelas | Cadeia age com direitos de quem chama | Usuário restrito não recebe trechos restritos |
| Funções governadas | Direitos de execução de quem chama verificados por chamada | Ferramenta fora dos direitos de quem chama é bloqueada |
| Credenciais externas | Referência a armazenamento de segredos | Nenhuma chave literal em código ou artefatos |

Permissão de endpoint sem disciplina de identidade a jusante deixa um túnel privilegiado pela cadeia.

## Armadilhas comuns

- Conceder direitos amplos de consulta ou manage porque o espaço de trabalho é interno.
- Executar recuperação e ferramentas sob uma única identidade poderosa de endpoint por conveniência.
- Embutir chaves de API como literais em notebooks ou artefatos registrados.
- Testar apenas com uma conta de administrador que detém cada privilégio.
- Presumir que instruções de prompt podem impor permissões que privilégios deveriam impor.

## Foco do exame

- Trave invocação ao endpoint com permissões de consulta e restrinja direitos manage.
- Preserve direitos de quem chama em índices, tabelas, funções e prompts a jusante.
- Referencie segredos de armazenamento governado em vez de embutir credenciais literais.
- Prove o desenho de acesso com casos de negação de usuários restritos.

## Resumo

- Permissão de consulta ao endpoint controla quem pode invocar a aplicação.
- Recursos a jusante impõem seus próprios privilégios por identidade.
- Uma única identidade túnel poderosa vaza evidência restrita.
- Credenciais pertencem a tratamento de segredos, nunca a literais em código.
- Testes de negação com chamadores restritos provam o desenho.
