---
id: ghc-l-6.1
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-6.1
lang: pt-br
title: Gerenciando configurações de privacidade, content exclusions e configuração do editor
summary: Configure as políticas de privacidade do GitHub Copilot, content exclusions e configurações do editor de IDE em contas pessoais e de
  organizações.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/how-tos/manage-your-account/manage-policies
  title: Managing GitHub Copilot policies as an individual subscriber (GitHub Docs)
  checked: 2026-12-18
  expect:
  - copilot settings
  - suggestions matching public code
  - organization or enterprise
- url: https://docs.github.com/en/copilot/how-tos/configure-content-exclusion/exclude-content-from-copilot
  title: Excluding content from GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - content exclusion
  - fnmatch
  - organization settings
- url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/set-up-copilot/configure-in-ide
  title: Configuring GitHub Copilot in your environment (GitHub Docs)
  checked: 2026-12-18
  expect:
  - configure advanced settings
  - disable completions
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
Uma equipe de engenharia reúne colaboradores individuais que usaram o Copilot Free em projetos paralelos e desenvolvedores corporativos que recebem licenças do Copilot Business pela organização da empresa. A equipe de segurança quer um baseline documentado que mostre quais configurações de privacidade ficam nas contas pessoais do GitHub e quais são políticas da organização, como excluir diretórios sensíveis do Copilot em diferentes repositórios e quais configurações locais do editor de IDE os desenvolvedores podem ajustar com segurança sem enfraquecer a conformidade.
:::

## O que você precisa saber

### Configurações de privacidade: contas individuais vs. Business e Enterprise

O local de gerenciamento das configurações de privacidade depende de como o desenvolvedor recebe acesso ao Copilot:

- **Planos individuais (Free, Student, Pro, Pro+, Max)**: Assinantes gerenciam as preferências no perfil do GitHub (**Foto do perfil > Copilot settings**). Eles escolhem se permitem ou bloqueiam sugestões que correspondam a código público, se habilitam ou desabilitam o Copilot cloud agent em repositórios pessoais e se permitem que o GitHub use prompts e sugestões para aprimorar modelos (há uma opção de desativação nas configurações pessoais).
- **Licenças atribuídas pela organização (Copilot Business e Copilot Enterprise)**: Quando uma organização atribui uma licença do Copilot a um usuário, as **configurações pessoais de recursos controlados por políticas são substituídas e bloqueadas** pelas políticas da organização ou da empresa. Por exemplo, um desenvolvedor que recebe uma licença por meio de uma organização do Enterprise Cloud não pode substituir **Suggestions matching public code** na página da conta pessoal. Além disso, as licenças Business e Enterprise nunca usam prompts ou completions para treinar os modelos de base do GitHub, e os administradores controlam separadamente **Opt in to user feedback collection** e **Opt in to preview features**.

### Configuração de content exclusions no escopo do repositório e da organização

Content exclusion impede que o Copilot leia arquivos sensíveis ou sugira completions dentro deles e de diretórios sensíveis (somente Copilot Business e Enterprise):

- **Exclusões para toda a organização**: Configuradas por proprietários da organização em **Organization Settings > Copilot > Content exclusion**. Todos os usuários com uma licença dessa organização herdam essas regras nos repositórios em que trabalham, e os administradores de repositório as veem em caixas cinzas somente para leitura.
- **Exclusões no nível do repositório**: Configuradas por administradores do repositório em **Repository Settings > Copilot > Content exclusion** (somente em repositórios pertencentes à organização com o Copilot habilitado). As regras afetam qualquer usuário do Copilot que trabalhe nesse repositório.
- **Sintaxe dos padrões**: As regras usam correspondência de caminhos `fnmatch` sem distinção entre maiúsculas e minúsculas (um caminho entre aspas por linha, com `#` para comentários), como `"/secrets/**"`, `"*.env"` ou `"credentials.*"`.

### Configurações do editor que controlam o comportamento local

Mesmo com políticas corporativas rigorosas, os desenvolvedores podem configurar a usabilidade local da IDE sem enfraquecer os limites de privacidade:

- **Habilitação por linguagem**: Desabilite inline completions para tipos específicos de arquivo (como `markdown`, `plaintext` ou `dotenv`) pelo ícone na barra de status da IDE ou nas configurações do editor (`github.copilot.enable` no VS Code; **Settings > Tools > GitHub Copilot** no JetBrains).
- **Exibição de inline suggestions e atalhos de teclado**: Ajuste a exibição do ghost text, alterne Next Edit Suggestions ou redefina os atalhos para aceitar ou dispensar sugestões (`Tab`, `Esc`, aceitar parte da palavra ou da linha).
- **Configurações de proxy e certificados personalizados**: Em redes corporativas que usam proxies com inspeção TLS, os desenvolvedores ou as implantações de managed settings configuram URLs de proxy HTTP e certificados CA na IDE para manter verificadas as conexões criptografadas do Copilot, em vez de desabilitar as verificações de certificado.

| Configuração / controle | Configurado por | Escopo | Bloqueado pela organização Business/Enterprise? |
| --- | --- | --- | --- |
| Correspondência de código público (`Allow` / `Block`) | Administrador individual ou da organização/empresa | Usuário ou toda a organização | Sim; as configurações da organização/empresa substituem as pessoais |
| Desativação de telemetria / treinamento de modelos | Assinante individual | Conta pessoal | Não é necessário; Business/Enterprise exclui o treinamento |
| Opção de adesão a feedback e recursos de visualização | Proprietário da organização ou da empresa | Usuários da organização ou da empresa | Controlada exclusivamente pelos administradores |
| Content exclusions (caminhos `fnmatch`) | Administrador do repositório ou proprietário da organização | Repositório pertencente à organização ou usuários com licença da organização | Regras da organização bloqueadas; administradores do repositório podem adicionar regras mais restritivas |
| Alternância de completions por linguagem e atalhos | Desenvolvedor na IDE | Editor local | Usabilidade local (a menos que a superfície da IDE seja desabilitada por política) |

## Como funciona na prática

Implemente um baseline claro de privacidade e configuração do editor para um novo repositório da organização.

Primeiro, no GitHub.com, configure os padrões de privacidade da organização em **Organization Settings > Copilot > Policies**:

1. Defina **Suggestions matching public code** como **Blocked**.
2. Deixe **Opt in to user feedback collection** desabilitado se a política interna de segurança proibir o compartilhamento de exemplos de prompts e respostas.
3. Em **Organization Settings > Copilot > Content exclusion**, exclua padrões comuns de segredos e conformidade em todos os repositórios:

```yaml
# Organization-wide Copilot content exclusions
- "*.pem"
- "*.key"
- "*.p12"
- "**/.env*"
- "/compliance/pii-schemas/**"
```

Em seguida, adicione content exclusions específicas do repositório em **Repository Settings > Copilot > Content exclusion** para caminhos exclusivos de um serviço (por exemplo, `"/config/billing-keys.json"`). Observe que os padrões herdados da organização aparecem automaticamente em caixas cinzas somente para leitura, acima da caixa do repositório.

Por fim, distribua um trecho recomendado de `.vscode/settings.json` (ou managed settings corporativas) para ajustar a usabilidade da IDE sem enfraquecer a segurança:

```json
{
  "github.copilot.enable": {
    "*": true,
    "plaintext": false,
    "markdown": true,
    "scminput": false
  },
  "github.copilot.editor.enableAutoCompletions": true
}
```

Confirme com uma conta de desenvolvedor que as configurações pessoais do Copilot no GitHub.com mostrem o filtro de código público bloqueado pela organização e que, ao abrir `.env.production` no VS Code, apareça uma barra diagonal sobre o ícone do Copilot na barra de status. Confirme também que desenvolvedores que executam o Copilot em IDEs JetBrains ou no Visual Studio aplicam as preferências correspondentes de completions por linguagem e os certificados CA do proxy, para que nenhuma pessoa da equipe recorra a flags inseguras de desativação de SSL. Registrar essa configuração de baseline na lista de verificação de onboarding evita que usuários com licenças individuais se afastem dos padrões de privacidade da organização ao configurar novas estações de trabalho ou trocar de editor.

### Diagnóstico guiado: diferenciar a política da preferência do editor

Use o escopo para diagnosticar um resultado inesperado. Uma pessoa da equipe relata que *.env consta em uma exclusão de conteúdo da organização, mas outro desenvolvedor consegue pedir sugestões em um arquivo Markdown. Isso não demonstra que a exclusão falhou: o padrão corresponde a arquivos de ambiente, não a Markdown, e as configurações locais por linguagem controlam se as sugestões em linha aparecem para esse tipo de arquivo. Antes de alterar a política, confirme o caminho exato, a regra que deveria corresponder, o contexto do assento e do repositório e o indicador de status do editor.

Trate os controles de privacidade e os de conveniência como itens de revisão separados. Uma exclusão da organização é um limite herdado para o contexto coberto do assento e do repositório. Um controle local por linguagem altera se o editor mostra sugestões para essa linguagem. Uma preferência do usuário não comprova que caminhos sensíveis estão excluídos, e não se deve enfraquecer uma exclusão correspondente antes de seu responsável confirmar o escopo. Verifique as configurações e a dica do indicador de status; depois, teste com um caminho inofensivo que deveria e outro que não deveria corresponder.

Ao integrar um segundo editor, compare o comportamento efetivo em vez de presumir que um trecho de configuração tenha suporte idêntico em todos os produtos. Registre qual política é controlada centralmente, qual preferência é local e como o desenvolvedor pode verificar cada uma. Inclua o caminho de exemplo, a correspondência esperada e o indicador de status observado. Isso permite revisar uma mudança posterior de política sem copiar código-fonte sensível para um ticket de suporte.

:::predict Evidência: a política da organização exclui *.env; um desenvolvedor vê sugestões em README.md sem o indicador de exclusão, e as sugestões em linha estão desativadas apenas para Markdown nas configurações locais. Isso comprova que a exclusão da organização está quebrada?
Não. README.md não corresponde à regra *.env, e o controle de Markdown é uma preferência local separada. Verifique a política com um arquivo de ambiente dentro do escopo e inspecione separadamente a configuração local de linguagem antes de concluir que algum dos controles falhou.
:::

:::warning Problemas comuns
- **Presumir que a opção pessoal de desativação do desenvolvedor se aplica ao laptop de trabalho**: Se o desenvolvedor entrar com uma conta pessoal do Copilot Free/Pro em vez de usar uma licença da organização, as content exclusions corporativas e as políticas da organização não se aplicam.
- **Desabilitar a verificação de certificados TLS nas configurações de proxy da IDE**: Definir `http.proxyStrictSSL: false` para contornar um erro de proxy corporativo enfraquece a segurança do transporte; instale corretamente o certificado CA raiz da empresa.
- **Esperar que content exclusions do repositório protejam repositórios pessoais**: A opção de content exclusion no nível do repositório só existe em repositórios pertencentes à organização.
- **Escrever exclusões com distinção entre maiúsculas e minúsculas esperando que `*.ENV` não seja excluído**: Os padrões de content exclusion `fnmatch` no GitHub Copilot não diferenciam maiúsculas de minúsculas.
- **Desativar o Copilot globalmente na IDE só para interromper completions ruidosas em Markdown**: Use configurações por linguagem (`"plaintext": false`, `"markdown": false`) em vez de desabilitar globalmente as linguagens de código.
:::

:::exam-lens Foco do exame
- Diferencie os controles de privacidade gerenciados por **assinantes individuais** das políticas aplicadas e bloqueadas pelas organizações do **Copilot Business** e do **Copilot Enterprise**.
- Saiba onde as **content exclusions** são configuradas (nas configurações da organização ou do repositório pertencente à organização), que elas usam padrões `fnmatch` sem distinção entre maiúsculas e minúsculas e como as regras da organização são herdadas pelos repositórios em modo somente para leitura.
- Reconheça as **configurações do editor** seguras da IDE (alternâncias de completions por linguagem, atalhos de teclado, Next Edit Suggestions, configurações de proxy/CA).
- Entenda por que a atribuição de uma licença cancela planos pessoais e aplica a postura de privacidade da organização.
:::

## Resumo

- Assinantes individuais controlam pessoalmente a filtragem de código público e a desativação do treinamento, enquanto licenças Business e Enterprise herdam políticas bloqueadas da organização/empresa e excluem o treinamento por padrão.
- Content exclusions usam padrões `fnmatch` sem distinção entre maiúsculas e minúsculas no nível da organização ou de repositórios pertencentes à organização.
- Desenvolvedores personalizam as configurações locais da IDE (alternâncias por linguagem, atalhos, preferências de exibição, configuração de proxy) sem substituir as proteções da organização.
- A combinação de licenças corporativas, content exclusions e certificados de proxy verificados mantém a produtividade dos desenvolvedores e a conformidade com os requisitos de privacidade.
