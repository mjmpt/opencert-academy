---
id: ghc-l-6.2
exam: github-copilot
lang: pt-br
title: Configuração do filtro de correspondência com código público nas sugestões
summary: Ative e configure os filtros de correspondência com código público do GitHub Copilot nas políticas pessoais e organizacionais e inspecione os logs de referências a código público quando permitido.
---

## Cenário

Uma responsável por conformidade de código aberto encontra um trecho de `fizzbuzz.js` em um pull request que corresponde a um repositório público no GitHub licenciado sob GPL-3.0. Ela pergunta como o GitHub Copilot verifica as sugestões em relação ao código público, por que o trecho apareceu no JetBrains IDE de um desenvolvedor quando outra equipe acreditava que a correspondência de código estava bloqueada e como os engenheiros podem inspecionar URLs exatos de repositórios e tipos de licença quando a correspondência de código é permitida. Você precisa configurar corretamente o filtro de código público e mostrar como auditar `[Public Code References]`.

## O que você precisa saber

### Como funciona o filtro de correspondência de sugestões com código público

Durante o outbound post-processing, o GitHub Copilot pode comparar sugestões de código candidatas com um enorme índice de código disponível publicamente no GitHub:

- **Janela de comparação (~150 caracteres)**: Na maioria dos produtos Copilot, o detector de duplicação verifica a sugestão de código gerada junto com o código ao redor, cobrindo cerca de **150 caracteres**, em relação aos repositórios públicos no GitHub.
- **Dois modos de política (`Block` e `Allow`)**:
  - **`Block` (Disabled for matching public code)**: Quando uma correspondência ou correspondência aproximada é detectada, a sugestão é **descartada e não é exibida** ao usuário. Esta é a configuração recomendada para bases de código comerciais proprietárias e uma medida de mitigação obrigatória para a indenização de IP comercial.
  - **`Allow` (Enabled for matching public code)**: As sugestões correspondentes são exibidas ao desenvolvedor. Em IDEs compatíveis, o Copilot registra **referências a código** que listam URLs de repositórios públicos correspondentes e as licenças de código aberto detectadas, como `MIT`, `GPL-3.0` ou `NOASSERTION` quando nenhum arquivo de licença é detectado.
- **Trechos curtos e idiomáticos**: Trechos muito curtos, abaixo do limite de comparação de ~150 caracteres, ou expressões triviais muito comuns não são tratados como correspondências substanciais, evitando falsos positivos em sintaxe básica como `for (let i = 0; i < n; i++)`.

### Onde a política é configurada e regras de precedência

- **Assinantes individuais**: Configurada em **Profile picture > Copilot settings > Suggestions matching public code** (`Allow` ou `Block`). Observe que as alterações se aplicam a todas as superfícies em que o usuário inicia sessão, a menos que uma organização as substitua.
- **Contas de organização e Enterprise**: Configurada em **Enterprise > AI controls** ou **Organization Settings > Copilot > Policies > Suggestions matching public code**. Se uma Enterprise bloquear a configuração, os proprietários da organização não poderão alterá-la, e a configuração da conta pessoal de qualquer usuário que receba um assento de uma organização será substituída e bloqueada de acordo com a escolha da organização.
- **Produtos que não oferecem suporte ao modo `Block`**: Se uma superfície ou cliente específico do Copilot não oferecer suporte ao modo `Block`, o Copilot recorrerá à exibição de referências a código público e ao registro delas quando houver suporte a referências a código (consulte a Copilot Feature Matrix: VS Code, Visual Studio, JetBrains IDEs e Eclipse oferecem suporte a referências a código, enquanto Xcode e Neovim não oferecem).

### Inspeção de `[Public Code References]` nos logs do IDE

Quando `Suggestions matching public code` está definido como `Allow` (ou quando se usa uma superfície compatível sem aplicação de `Block`), aceitar uma sugestão que corresponda a código público grava uma entrada **`[Public Code References]`** no log do IDE:

- Em **JetBrains IDEs**: Abra **Help > Show Log in Finder/Explorer** (por exemplo, `idea.log`) e pesquise `[Public Code References]`.
- No **Visual Studio Code**: Abra o painel de saída **GitHub Copilot** ou **GitHub Copilot Log** e procure entradas `[Public Code References]` (e links de referência clicáveis na interface de chat e referências a código).

Cada entrada do log registra:
1. O timestamp em que você aceitou a sugestão.
2. O caminho do arquivo de destino, o número da linha e o número da coluna.
3. Uma lista numerada de URLs públicos correspondentes do GitHub, com SHAs de commit permanentes e o identificador de licença SPDX do repositório (por exemplo, `[GPL-3.0]` ou `[NOASSERTION]`).

| Modo / cenário | Comportamento diante de uma correspondência com código público de ~150 caracteres | Visibilidade para o desenvolvedor | Mais adequado para |
| --- | --- | --- | --- |
| `Block` (org/Enterprise ou pessoal) | A sugestão é suprimida antes de ser renderizada | Nenhuma correspondência é exibida; somente conclusões originais ou mais curtas | Desenvolvimento comercial proprietário e conformidade |
| `Allow` em IDE compatível (VS Code, JetBrains, VS, Eclipse) | A sugestão é renderizada; as referências são registradas quando aceita | `[Public Code References]` mostra URL, SHA do commit e licença | Exploração de código aberto ou equipes que auditam a compatibilidade das licenças |
| Superfície `Block` sem suporte | Recorre à exibição de referências quando houver suporte | Consulte a Copilot Feature Matrix para verificar o suporte a referências a código | Equipes que padronizam o uso de IDEs completos compatíveis |

## Como funciona na prática

Verifique e bloqueie o filtro de código público em uma Enterprise ou organização e pratique a auditoria de `[Public Code References]` em um sandbox de teste no qual `Allow` esteja intencionalmente permitido.

Primeiro, para **bloquear** correspondências com código público em uma organização no GitHub.com:

1. Acesse **Organizations > Your Organization > Settings > Copilot > Policies** (ou **Enterprise > AI controls** para bloquear a configuração em todas as organizações).
2. Localize **Suggestions matching public code**.
3. Selecione **Disabled** (ou **Blocked**, dependendo do controle da interface) e confirme em **Save**.
4. Verifique nas **Copilot settings** pessoais de um membro se o menu suspenso agora aparece como herdado/desativado pela organização.

Segundo, em uma organização de pesquisa de código aberto que define **Suggestions matching public code** como **Allowed**, inspecione o log do IDE após aceitar uma conclusão de algoritmo clássico (como `fizzBuzz`):

```text
2026-12-18 09:22:12,045 [5581906] INFO - #copilot - [Public Code References] Text found matching public code in file:///Users/dev/repos/sample/fizzbuzz.js [Ln 1, Col 10] near fizzBuzz() ...:
1) [NOASSERTION] https://github.com/example-org/todos/blob/ae427a721c7784da64a619ba17f60637fe1cc819/Loops/fizzbuzz/fizzbuzz.js
2) [GPL-3.0] https://github.com/example-dev/algocasts/blob/34b423517486f908ca167b390d3b8bd05653829f/exercises/fizzbuzz/index.js
```

Ao ler essa entrada do log, o engenheiro vê imediatamente que a correspondência #2 tem uma licença copyleft `[GPL-3.0]` e que a correspondência #1 tem `[NOASSERTION]` (todos os direitos reservados por padrão quando não existe um arquivo de licença), o que leva o desenvolvedor a reescrever a lógica de forma independente ou substituí-la antes de abrir um pull request.

## Erros comuns

- **Presumir que o modo `Allow` não deixa nenhum registro de correspondências com licenças de código aberto**: Mesmo quando `Allow` está selecionado, IDEs compatíveis registram `[Public Code References]` com URLs exatos de repositórios e identificadores de licença para que as equipes possam auditar as correspondências.
- **Esperar que uma linha de 20 caracteres acione o filtro de ~150 caracteres**: Instruções boilerplate curtas, abaixo da janela de comparação, não são bloqueadas, pois a sintaxe básica é universal.
- **Tentar alterar a configuração de código público nas configurações pessoais do GitHub ao usar um assento da organização**: As políticas da organização e da Enterprise substituem e bloqueiam as preferências pessoais.
- **Usar um editor sem suporte, como Neovim, e presumir que os logs de referências a código existam**: De acordo com a Copilot Feature Matrix, VS Code, Visual Studio, JetBrains IDEs e Eclipse oferecem suporte a referências a código, mas Xcode e Neovim não.
- **Tratar `[NOASSERTION]` como “domínio público / livre para copiar”**: `[NOASSERTION]` significa apenas que o detector de licenças do GitHub não conseguiu identificar um arquivo de licença padrão. Na ausência de confirmação em contrário, aplica-se legalmente a reserva de todos os direitos.

## Foco do exame

- Saiba qual é a janela de comparação de **~150 caracteres** usada pelo filtro de correspondência de código público do Copilot durante o outbound post-processing.
- Diferencie **`Block`** (suprime sugestões correspondentes ou aproximadamente correspondentes antes de exibi-las; obrigatório para a proteção de IP comercial) de **`Allow`** (exibe sugestões e gera **`[Public Code References]`** com URLs de repositórios e identificadores de licença).
- Lembre-se de como as configurações pessoais são substituídas pelas políticas da organização/Enterprise quando o usuário tem um assento atribuído pela organização.
- Reconheça `[NOASSERTION]` em comparação com licenças SPDX explícitas, como `[GPL-3.0]`, nos logs de referência do IDE.

## Resumo

- O filtro de código público do GitHub Copilot verifica as sugestões e cerca de 150 caracteres do código ao redor em relação aos repositórios públicos do GitHub.
- Definir a política como `Block` descarta correspondências e correspondências aproximadas antes da exibição e atende a uma proteção importante para a proteção de IP comercial.
- Definir a política como `Allow` (ou usar uma superfície sem o modo `Block`) permite que os desenvolvedores inspecionem os logs `[Public Code References]`, que mostram URLs correspondentes e tipos de licença.
- As políticas da organização e da Enterprise substituem as preferências dos assinantes individuais em todos os assentos atribuídos pela organização.
