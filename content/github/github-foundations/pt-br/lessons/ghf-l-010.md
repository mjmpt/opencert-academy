---
exam: github-foundations
lang: pt-br
id: ghf-l-010
title: Gerenciar arquivos do repositório por meio de uma alteração revisada
summary: Criar e revisar alterações em arquivos.
---

## Cenário

Uma equipe regional de operações mantém um repositório para a configuração de sites. Um responsável por um serviço solicita um novo runbook e uma pequena correção em um arquivo de contatos existente antes de uma janela de manutenção programada. Vários operadores podem gravar no repositório, mas a branch padrão é protegida e os revisores precisam de um registro claro do que foi alterado.

## O que você precisa saber

### Criar um arquivo no local correto

O editor web do GitHub pode criar um arquivo quando você tem acesso de gravação. Navegue até o repositório e a pasta pretendida, use **Add file** e, em seguida, **Create new file**. Insira um nome de arquivo, incluindo a extensão. Uma barra no nome do arquivo cria um caminho de diretório aninhado. Visualize o conteúdo renderizado antes de propor a alteração. O arquivo não é útil apenas por existir; seu nome, local e relação com a documentação próxima devem facilitar sua localização.

Se não tiver acesso de gravação, o GitHub pode bifurcar o projeto para sua conta pessoal e ajudar você a enviar uma solicitação de pull. Esse comportamento permite contribuir sem conceder acesso direto ao repositório de origem. Os conjuntos de regras do repositório também podem bloquear uma alteração proposta, portanto, uma falha ao criar o arquivo pode refletir uma política, em vez de um problema no editor. Não contorne a restrição publicando uma cópia em outro lugar. Pergunte a um administrador do repositório qual caminho de contribuição está aprovado.

### Enviar um arquivo existente

Use o fluxo de envio quando o arquivo de origem já existir em sua estação de trabalho. A interface do navegador do GitHub aceita até 100 arquivos por vez e limita cada arquivo enviado pelo navegador a 25 MiB. O envio pela linha de comando do Git aceita arquivos de até 100 MiB cada; arquivos maiores exigem Git Large File Storage. Esses são limites do serviço, não tamanhos de arquivo recomendados. Um arquivo compactado gerado de 20 MiB pode estar dentro do limite do navegador, mas ainda assim ser uma alteração inadequada no repositório se deveria ficar no armazenamento de artefatos.

O envio pelo navegador não aplica o comportamento `.gitattributes`, como a conversão automática de terminações de linha. Se o repositório depender dessas regras, use Git para que os atributos sejam aplicados no fluxo normal de checkout e commit. Considere também se o arquivo é código-fonte, saída gerada, um artefato ou um segredo. Nunca coloque credenciais ou tokens pessoais em um repositório. A proteção contra envio pode bloquear segredos reconhecidos no navegador, mas isso é um controle de segurança, não um motivo para enviar material confidencial e verificar se ele passa.

### Tornar uma alteração revisável

Um commit registra uma alteração no histórico do repositório. Para uma branch padrão protegida, proponha alterações em uma nova branch e abra uma solicitação de pull. Inclua uma mensagem de commit breve que descreva o trabalho e use a solicitação de pull para explicar o motivo operacional, os arquivos afetados e a validação realizada. Um revisor deve conseguir relacionar a solicitação ao tíquete e decidir se a alteração é segura.

A pré-visualização é importante para Markdown, imagens e documentos estruturados. Um arquivo pode ser sintaticamente válido, mas induzir a erro quando renderizado. Verifique os títulos, links, tabelas, blocos de código e caminhos relativos. Para configurações, revise o diff real e valide-o com o analisador ou a ferramenta pertinente antes de solicitar aprovação. Não descreva um arquivo como testado quando apenas inspecionou sua pré-visualização renderizada.

### Escolher um método que preserve o comportamento do repositório

| Método | Mais adequado para | Controle a lembrar |
|---|---|---|
| Editor web do GitHub | Uma pequena alteração de texto ou um novo arquivo Markdown | Pré-visualização, escolha da branch e política de revisão |
| Envio pelo navegador | Alguns arquivos existentes que não dependem de atributos do Git | 25 MiB por arquivo e comportamento das terminações de linha |
| Linha de comando do Git | Alterações repetíveis, regras de atributos e arquivos maiores | Inspecione o diff e prepare apenas os caminhos pretendidos |
| Git LFS | Ativos grandes rastreados que excedem os limites normais de arquivos | Confirme a política de LFS do repositório e o acesso |

Um repositório pode usar modelos e automação para facilitar a adição dos arquivos esperados. Siga essas convenções em vez de inventar uma nova estrutura de diretórios para uma única solicitação. O proprietário do arquivo ou o guia de contribuição pode especificar requisitos de nomenclatura, metadados ou validação.

## Como funciona na prática

O tíquete de operações solicita `runbooks/edge-cache-restart.md` e uma correção em `contacts/region-west.yaml`. Primeiro, o operador confirma o repositório de destino e consulta as instruções de contribuição. A branch padrão é protegida, então o operador cria uma branch de trabalho em vez de fazer commit diretamente nela.

Para o runbook, o operador seleciona **Add file** e, em seguida, **Create new file**, insere `runbooks/edge-cache-restart.md` e escreve o procedimento com pré-requisitos, impacto, reversão e verificação. A barra cria o caminho aninhado quando necessário. O operador pré-visualiza o Markdown e verifica se cada comando está claramente identificado e é seguro para o host pretendido. Para a correção em YAML, o operador usa o checkout local porque `.gitattributes` do repositório normaliza as terminações de linha e há um validador de YAML disponível.

A revisão local verifica apenas os arquivos solicitados:

```text
git status --short
git diff --check
git diff -- runbooks/edge-cache-restart.md contacts/region-west.yaml
```

O operador valida o YAML com o comando documentado pelo projeto e, em seguida, faz commit dos dois arquivos com uma mensagem como `Document edge cache restart`. Na solicitação de pull, a descrição inclui um link para o tíquete, informa a janela de manutenção prevista e registra o resultado da validação. Um revisor confirma a branch de destino, os caminhos dos arquivos, o conteúdo e as verificações de política antes da aprovação. Após a mesclagem, o solicitante verifica se o runbook aparece no repositório e se o valor de contato corresponde ao registro aprovado.

Essa sequência evita um erro comum: considerar o envio bem-sucedido de um arquivo como conclusão. A alteração está concluída quando o conteúdo pretendido está na branch revisada, os controles do repositório são aprovados e o responsável operacional confirma o resultado. Se a interface recusar uma gravação, determine se a recusa foi causada por acesso, proteção da branch ou um conjunto de regras. Não copie o arquivo para um repositório pessoal não rastreado como alternativa.

### Aplicar o mesmo raciocínio a outras alterações

Para uma correção de uma linha no README, o editor do navegador pode ser suficiente. Para um lote de arquivos gerados, uma branch local oferece melhor controle do diff e uma validação repetível. Para um artefato binário de lançamento, use a política de artefatos ou LFS do projeto em vez de tratar o repositório de código-fonte como armazenamento de uso geral. Selecione o fluxo de trabalho com base no comportamento do repositório que precisa ser preservado, não apenas no botão mais rápido.

## Armadilhas comuns

- **Editar diretamente a branch padrão.** Use a branch aprovada e o fluxo de solicitação de pull quando a proteção exigir revisão.
- **Presumir que o envio pelo navegador aplica atributos do Git.** Use um fluxo local do Git quando terminações de linha ou filtros forem relevantes.
- **Tratar um limite de tamanho como recomendação de projeto.** Armazene produtos de compilação grandes no sistema de artefatos aprovado.
- **Enviar um segredo porque há proteção contra envio.** Mantenha segredos fora do controle de versão e use o armazenamento de segredos aprovado.
- **Ignorar as convenções do repositório.** Consulte as orientações de contribuição, a nomenclatura e a validação antes de adicionar um novo caminho.

## Foco do exame

- Escolher entre criar um arquivo na interface web, enviar um arquivo existente e usar Git.
- Reconhecer como o acesso, a proteção de branch e os conjuntos de regras afetam as alterações em arquivos.
- Identificar os limites de tamanho de envio pelo navegador e pela linha de comando.
- Explicar por que o histórico do repositório e a revisão por solicitação de pull apoiam a colaboração controlada.

## Resumo

- O GitHub permite criar arquivos no navegador e enviar arquivos existentes.
- Uma barra em um novo nome de arquivo cria um caminho aninhado.
- Os envios pelo navegador têm comportamento diferente do Git quanto ao tamanho e a `.gitattributes`.
- As alterações em branches protegidas devem seguir o processo de revisão do repositório.
- Valide o conteúdo e inspecione o diff antes de solicitar aprovação.
