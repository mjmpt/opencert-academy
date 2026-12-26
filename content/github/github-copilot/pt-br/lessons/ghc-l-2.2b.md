---
id: ghc-l-2.2b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-2.2
lang: pt-br
title: Sessões interativas, geração de scripts e gerenciamento de arquivos na Copilot CLI
summary: Execute sessões interativas confiáveis na GitHub Copilot CLI, reverta edições, gere scripts de forma programática e aplique aprovações
  de ferramentas com privilégio mínimo.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/how-tos/copilot-cli/use-copilot-cli/overview
  title: Using GitHub Copilot CLI (GitHub Docs)
  checked: 2026-12-18
  expect:
  - trust the files
  - permission prompts
  - copilot
- url: https://docs.github.com/en/copilot/how-tos/copilot-cli/automate-copilot-cli/run-cli-programmatically
  title: Running GitHub Copilot CLI programmatically (GitHub Docs)
  checked: 2026-12-18
  expect:
  - --allow-tool
  - --no-ask-user
  - --assisted-approval
- url: https://docs.github.com/en/copilot/how-tos/copilot-cli/use-copilot-cli/roll-back-changes
  title: Rolling back changes in GitHub Copilot CLI (GitHub Docs)
  checked: 2026-12-18
  expect:
  - /undo
  - /rewind
  - esc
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
Um engenheiro de release usa a GitHub Copilot CLI para fazer triagem de builds de CI com falha, gerar scripts shell de rotação de logs e editar manifestos de implantação em um repositório. Ontem, o Copilot modificou três arquivos YAML na direção errada durante uma refatoração complexa, e o engenheiro também quer automatizar resumos noturnos de notas de lançamento em um shell script sem conceder ao Copilot acesso irrestrito de shell no runner de build. Você precisa dominar a confiança em sessões interativas, os controles de reversão, a geração programática de scripts e as flags seguras de permissão.
:::

## O que você precisa saber

### Sessões interativas e confiança no diretório

Quando você executa `copilot` dentro de um diretório de projeto, a Copilot CLI primeiro pergunta se você confia nos arquivos daquela pasta, porque o Copilot pode ler, modificar e executar arquivos nela e abaixo dela:

1. **Yes**: Confia no diretório apenas para a sessão atual.
2. **Yes, and remember this folder for future sessions**: Salva a confiança de forma persistente para execuções futuras (apropriado apenas para repositórios que você controla totalmente).
3. **No (`Esc`)**: Sai imediatamente.

Dentro de uma sessão ativa, você interage usando prompts em linguagem natural, referências de arquivo `@path` e comandos com barra:

- **`/plan` ou `Shift + Tab` (Plan mode)**: Solicita que o Copilot analise o repositório, faça perguntas de esclarecimento e apresente um plano de implementação antes de modificar arquivos.
- **`/autopilot` ou `Shift + Tab` (Autopilot mode)**: Executa edições em várias etapas e verificações autonomamente até concluir o resultado solicitado e as checagens de teste.
- **`/context` e `/chronicle`**: Inspeciona o uso da janela de contexto de tokens ou consulta o histórico local de sessões passadas armazenado em `~/.copilot/session-state/`.
- **`/permissions show` e `/permissions manual`**: Visualiza ou impõe prompts manuais de aprovação de ferramentas.

Quando uma ferramenta propõe modificar um arquivo ou executar comandos (`touch`, `chmod`, `node`, `sed`, `git`), o Copilot pede para você permitir uma vez, permitir na sessão atual ou lembrar a aprovação para aquele repositório ou diretório.

### Cancelando operações e revertendo alterações em arquivos

A Copilot CLI separa a interrupção de trabalho em andamento da reversão de edições de arquivos concluídas:

- **Cancelar trabalho em andamento**: Pressione `Esc` uma vez para ver um lembrete e duas vezes para interromper uma operação ativa de forma limpa (ou uma vez para fechar um diálogo ou negar um prompt de permissão). Pressione `Ctrl + C` para cancelamento imediato.
- **Reverter alterações concluídas**: Quando o Copilot estiver ocioso, pressione `Esc` duas vezes ou digite `/undo` (alias `/rewind`). Você pode escolher retroceder apenas o histórico da conversa ou **tanto a conversa quanto os arquivos que o Copilot alterou**. O rewind funciona em qualquer diretório, mesmo fora de repositórios Git, e restaura somente os arquivos modificados pelo Copilot.

### Modo programático, geração de scripts e gerenciamento de arquivos

Para scripts, cron jobs e fluxos de CI, passe um único prompt com `-p` (`--prompt`) ou redirecione a entrada padrão (`echo "..." | copilot`). Observe que a entrada via pipe é ignorada se `-p` também for fornecido.

As flags principais para automação segura e determinística incluem:

- **`-s`**: Modo silencioso que suprime estatísticas da sessão e decorações de banner, retornando apenas o texto da resposta para encadeamento limpo no shell.
- **`--no-ask-user`**: Desativa prompts interativos de perguntas de esclarecimento quando não há humano presente no terminal.
- **`--model`**: Fixa um modelo de IA específico para saída consistente entre execuções de CI.
- **`--allow-tool=TOOL` e `--allow-url=URL`**: Concede acesso de privilégio mínimo a ferramentas específicas (por exemplo `'shell(git log)'`) ou domínios em vez de acesso irrestrito.
- **`--assisted-approval`**: Usa uma revisão de segurança baseada em modelo para aprovar solicitações elegíveis de baixo risco quando não é possível enumerar todas as ferramentas antecipadamente, ainda negando solicitações que exijam aprovação humana em execuções sem supervisão.
- **`--allow-all` (`--yolo`)**: Combina `--allow-all-tools`, `--allow-all-paths` e `--allow-all-urls`. Reserve isso estritamente para sandboxes isolados ou contêineres efêmeros.
- **`--add-dir=DIRECTORY`**: Permite acesso de leitura e escrita a um diretório adicional fora do diretório de trabalho atual.

| Tarefa ou necessidade de segurança | Controle interativo na CLI | Flag / padrão programático da CLI |
| --- | --- | --- |
| Evitar edições de arquivo não revisadas | Mudar primeiro para Plan mode (`/plan`) | Omitir `--allow-all`; revisar saída com `-s` |
| Desfazer alterações indesejadas em arquivos | Pressionar `Esc` duas vezes ou executar `/undo` / `/rewind` | Rodar dentro de uma branch Git limpa e `git diff` |
| Restringir comandos de shell | Escolher aprovação manual (`Yes` uma vez) ou `/permissions manual` | `--allow-tool='shell(git log)'` ou `--assisted-approval` |
| Capturar saída limpa de script | Copiar resposta ou redirecionar artefato da sessão | `copilot -p "..." -s --no-ask-user` |
| Retomar uma execução interrompida | Retomar do armazenamento local de sessões | `copilot --resume=SESSION-ID` impresso na saída |

## Como funciona na prática

Suponha que você precise gerar um script validado de rotação de logs de forma interativa e depois automatizar resumos semanais de notas de lançamento com segurança no CI.

Primeiro, inicie uma sessão interativa no seu repositório e planeje antes de editar:

```text
$ copilot
> /plan Create scripts/rotate-logs.sh to compress logs older than 7 days in /var/log/app, verify syntax with shellcheck, and add a dry-run flag.
```

Revise as etapas propostas, aprove a criação do arquivo quando solicitado e inspecione o `scripts/rotate-logs.sh` gerado. Se o Copilot modificar acidentalmente um arquivo de configuração não relacionado ao ajustar caminhos, reverta imediatamente sem perder todo o workspace:

```text
> /undo
```

Selecione a opção para retroceder tanto a conversa quanto os arquivos modificados pelo Copilot e então refine seu prompt para direcionar apenas `scripts/rotate-logs.sh`.

Segundo, execute um comando programático em um shell script ou pipeline de CI para gerar um resumo de changelog sem conceder permissões de escrita ou de shell arbitrário:

```sh
# Generate a clean Markdown summary using read-only git log access
NOTES=$(copilot -p 'Summarize commits since v2.4.0 grouped by feat and fix in Markdown' \
  -s \
  --no-ask-user \
  --allow-tool='shell(git log)')

printf "%s\n" "$NOTES" > RELEASE_NOTES_DRAFT.md
```

Observe as aspas simples ao redor do prompt para evitar expansão de variáveis ou crases do bash, a flag `-s` para captura limpa em stdout, `--no-ask-user` para o CI nunca travar esperando entrada e `--allow-tool='shell(git log)'` para impor privilégio mínimo.

### Usar confiança, cancelamento e reversão como controles separados

A confiança do diretório determina se a CLI pode trabalhar com os arquivos de uma localização e de suas subpastas. Escolha confiança somente para a sessão quando o repositório não for um espaço de trabalho pessoal duradouro ou quando a tarefa for uma revisão pontual. Lembrar a confiança é mais conveniente para um repositório controlado pelo operador, mas não deve ser usado para contornar permissões normais do sistema de arquivos. Antes de iniciar uma tarefa de agente, verifique o diretório atual e o estado do repositório para deixar o escopo claro.

Cancelamento e reversão resolvem problemas diferentes. Cancele uma operação ainda em andamento quando o plano ou comando proposto estiver errado. Quando a CLI estiver ociosa, `/undo` ou `/rewind` pode reverter alterações de arquivos concluídas pelo próprio Copilot. Inspecione imediatamente o diff resultante. O recurso não é um backup geral de controle de versão e não restaura alterações feitas por uma pessoa ou outro processo. Uma branch limpa e o histórico normal do Git continuam sendo proteções úteis para trabalhos que precisem de uma recuperação mais ampla.

A saída programática deve ter um contrato explícito. Se um trabalho agendado espera Markdown, especifique os títulos e agrupamentos e envie a resposta gerada para um arquivo de rascunho para revisão. Não permita que um resumo gerado publique diretamente uma versão ou faça uma alteração operacional. `-s` reduz a decoração do terminal, enquanto `--no-ask-user` evita perguntas interativas sem operador; nenhuma das opções valida a resposta. As permissões limitadas de `--allow-tool` devem nomear somente os comandos necessários para a tarefa, e uma etapa de gravação feita pelo script ao redor continua sendo uma ação separada que precisa de revisão.

Revise as aprovações de ferramentas depois da sessão. Uma aprovação lembrada pode continuar ativa depois do comando imediato e se aplicar a prompts posteriores naquele diretório. Use `/permissions show` para inspecionar as regras efetivas e volte à aprovação manual se a tarefa mudar. Nunca use `--allow-all` sem restrições apenas para fazer um trabalho de CI parar de aguardar. Se um trabalho não puder operar com uma lista de permissões restrita e um caminho de saída auditável, mantenha-o supervisionado ou redesenhe a tarefa antes de automatizá-la.

:::predict Evidência: uma sessão interativa alterou três arquivos YAML sem relação entre si, enquanto o trabalho noturno precisa apenas de um resumo Markdown de `git log`. Quais opções de recuperação e permissão são adequadas para essas tarefas?
Resposta: use `/undo` ou `/rewind` para alterações concluídas pelo Copilot e inspecione o diff; no trabalho, use uma lista restrita `shell(git log)` e gere um rascunho sem aprovação ampla.
:::

:::warning Armadilhas comuns
- **Passar tanto stdin via pipe quanto `-p`**: Quando ambos são fornecidos, a Copilot CLI ignora a entrada via pipe e lê apenas `-p`.
- **Usar `--allow-all` (`--yolo`) em uma estação de trabalho compartilhada**: A aprovação ampla desabilita verificações de ferramentas, caminhos e URLs e só deve ser usada dentro de sandboxes isolados.
- **Omitir `-s` e `--no-ask-user` em scripts de CI**: Sem `-s`, banners e metadados da sessão poluem o stdout; sem `--no-ask-user`, execuções sem supervisão podem travar ou falhar em perguntas de esclarecimento.
- **Achar que `/undo` exige Git**: `/undo` (ou `/rewind`) rastreia as próprias edições de arquivo feitas pelo Copilot e as restaura mesmo em pastas sem Git, embora reverta apenas arquivos que o Copilot alterou.
- **Esquecer de verificar `/permissions show` após aprovar ferramentas para um repositório**: Aprovações persistentes de diretório permanecem ativas nas sessões futuras naquela pasta até serem redefinidas.
:::

:::exam-lens Foco do exame
- Conhecer as opções de confiança de diretório ao iniciar `copilot` e como os prompts de permissão de ferramentas delimitam aprovações (uma vez, sessão ou diretório/repositório).
- Distinguir o cancelamento de uma tarefa ativa (`Esc` duas vezes ou `Ctrl + C`) da reversão de alterações de arquivos concluídas (`/undo`, `/rewind` ou `Esc` duas vezes quando ocioso).
- Reconhecer flags programáticas: `-p`/`--prompt`, `-s`, `--no-ask-user`, `--allow-tool`, `--allow-url`, `--assisted-approval`, `--add-dir` e por que `--allow-all` pertence apenas a sandboxes.
- Entender como a Copilot CLI impõe geração de scripts e gerenciamento de arquivos com privilégio mínimo.
:::

## Resumo

- Sessões interativas da Copilot CLI começam com confiança explícita no diretório e oferecem os modos Plan, Ask/Execute e Autopilot.
- `/undo` (`/rewind`) restaura arquivos alterados pelo Copilot e funciona mesmo fora de repositórios Git.
- Execuções programáticas usam `-p` ou stdin via pipe, `-s` para saída limpa, `--no-ask-user` para execução sem supervisão e permissões com escopo `--allow-tool` / `--allow-url`.
- Reserve `--allow-all` para sandboxes isolados e use `--assisted-approval` ou listas explícitas de permissão em automações de produção.
