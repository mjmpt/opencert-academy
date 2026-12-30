---
id: ghs-l-4.4
exam: github-advanced-security
lang: pt-br
title: "Personalizando operações do CodeQL e solucionando falhas de varredura"
summary: "Ajuste alocação de memória, threads e cache de dependências do CodeQL, e diagnostique sistematicamente bancos de dados vazios, erros de autobuild e falhas de envio de SARIF."
---

:::brief Quebra noturna de build após crescimento do monorepo
O monorepo C++ e Python de uma empresa de robótica ultrapassou 900.000 linhas de código, e as execuções noturnas do CodeQL passaram a falhar de forma imprevisível. Às segundas-feiras, o ramo C++ falha com `No source code was seen during the build` após uma mudança de cache de build; às terças-feiras, o ramo JavaScript atinge erro de falta de memória durante a avaliação de consultas; e uma etapa personalizada de SARIF de terceiros falha com `413 Payload Too Large`. Resolver esses erros operacionais exige ajuste direcionado do workflow, e não desabilitar a verificação de código.
:::

## Ajustando o desempenho e a alocação de recursos do CodeQL

Repositórios grandes pressionam CPU, memória e E/S de disco tanto na extração do banco de dados quanto na avaliação de consultas QL. Antes de dividir repositórios ou remover consultas, aplique três otimizações no nível do workflow em `github/codeql-action`:

1. **Alocar memória e threads explicitamente (`ram` e `threads`)**: Por padrão, `github/codeql-action/analyze` reserva uma fração conservadora da memória do host e usa todos os núcleos lógicos. Em runners padrão hospedados no GitHub de 2 vCPUs / 7 GB, bancos de dados grandes de TypeScript ou C++ podem esgotar a heap da JVM ou provocar saturação de swap. Migrar para runners maiores hospedados no GitHub (por exemplo, 8 núcleos / 32 GB) e ajustar explicitamente `ram` (em MB) e `threads` evita encerramentos por falta de memória enquanto mantém a contenção de threads controlada.
2. **Excluir diretórios gerados, de fornecedores terceiros e de testes (`paths-ignore`)**: Configure `paths-ignore` dentro de um arquivo de configuração CodeQL (`.github/codeql/codeql-config.yml`) em vez de fazê-lo apenas no gatilho do workflow. Excluir `vendor/**`, `dist/**`, `third_party/**` e saídas protobuf geradas reduz drasticamente o tamanho do banco de dados e o tempo de execução das consultas sem omitir a lógica da aplicação.
3. **Armazenar em cache dependências de build, não o banco de dados CodeQL**: Use `actions/cache` (ou caches integrados de `setup-java` / `setup-node`) para dependências Maven, Gradle, npm e Cargo, de modo que etapas `manual` ou `autobuild` gastem segundos restaurando pacotes em vez de minutos baixando-os. Nunca reutilize um banco de dados CodeQL antigo entre commits diferentes, pois bancos parciais deixam escapar alterações de fluxo de dados entre arquivos.

```yaml
- name: Initialize CodeQL
  uses: github/codeql-action/init@v3
  with:
    languages: c-cpp
    build-mode: manual
    ram: 24576
    threads: 4
    config-file: ./.github/codeql/codeql-config.yml

- name: Build without reusing stale object files
  run: |
    cmake -S . -B build -DCMAKE_BUILD_TYPE=Release
    cmake --build build --clean-first

- name: Perform CodeQL Analysis
  uses: github/codeql-action/analyze@v3
  with:
    ram: 24576
    threads: 4
    upload-database: false
```

Observe o sinalizador `--clean-first` no build do CMake. Por que o cache incremental de arquivos objeto `.o` compilados quebra o CodeQL? Porque o CodeQL instrumenta invocações do compilador durante a fase de build para capturar sintaxe e tipos do código-fonte. Se uma ferramenta de build pular a recompilação de arquivos `.cpp` porque artefatos `.o` em cache já existem de uma execução anterior do workflow, o CodeQL nunca enxerga esses arquivos-fonte.

:::warning Saídas de build em cache causam bancos de dados CodeQL vazios
Armazenar em cache diretórios de objetos compilados (`build/`, `target/`, `.gradle/caches/build-cache`) entre execuções de CI pode fazer `make`, `gradle` ou `cmake` pularem totalmente a compilação. Quando zero arquivos são compilados durante a janela de build do CodeQL, `analyze` falha com **`No source code was seen during the build`**. Sempre execute um build limpo (ou desabilite o cache de saídas de build para o job CodeQL mantendo habilitados os caches de download de dependências).
:::

## Modos comuns de falha e causas raiz

Quando um job de verificação CodeQL ou de terceiros falha, associe a assinatura exata do erro à sua causa subjacente:

| Sintoma de erro | Causa raiz provável | Ação corretiva |
|---|---|---|
| `No source code was seen during the build` | Ferramenta de build pulou compilação (arquivos `.o` em cache), diretório de trabalho incorreto ou wrapper de compilador não suportado | Execute build limpo (`--clean-first` / `mvn clean`), verifique `build-mode: manual` ou teste `build-mode: none` onde suportado |
| `We were unable to automatically build your code` | `autobuild` não conseguiu inferir scripts personalizados, autenticação de registro privado ou bibliotecas de SO ausentes | Instale dependências de SO necessárias, altere `build-mode` para `manual` e invoque comandos exatos de build |
| Falta de memória (`Java heap space` / saída 137) | Base de código ou suíte de consultas excede a RAM do runner | Mude para runner maior, defina `ram` e reduza `threads`, exclua `dist/` e `vendor/` via `paths-ignore` |
| `SARIF file is too large` / HTTP 413 | Envio sem compactação ou SARIF compactado com gzip excede 10 MB | Compacte o SARIF com gzip antes do envio, divida varreduras de monorepo por diretório e `category` ou filtre regras ruidosas não relacionadas à segurança |
| `Resource not accessible by integration` (HTTP 403) | Job sem `security-events: write` ou executando em contexto de fork não confiável | Adicione `security-events: write` em `permissions` do job para execuções confiáveis de branch/PR |
| Envio do banco de dados falha ou atinge timeout em `analyze` | Proxy de rede, pacote de banco de dados superdimensionado ou limites de disco do GHES | Defina `upload-database: false` se o armazenamento de artefatos de banco de dados não for necessário; verifique acesso HTTPS de saída do runner |

## Fluxos de diagnóstico e laboratório de solução de problemas

Quando os logs não apontam imediatamente uma falha, habilite o **registro de depuração do CodeQL (debug logging)** passando `debug: true` para `github/codeql-action/init@v3` (ou definindo o segredo de repositório `ACTIONS_STEP_DEBUG` como `true`) e definindo temporariamente `upload: false` em `analyze@v3` para inspecionar localmente o artefato SARIF gerado com `actions/upload-artifact`. Você também pode verificar quais arquivos o CodeQL realmente extraiu usando o comando `codeql database print-baseline` em um pacote de banco de dados baixado.

Percorra a árvore de decisão interativa de solução de problemas abaixo para diagnosticar uma falha com múltiplos sintomas no monorepo de robótica.

```oca-lab
{
  "id": "ghs-l-4-4-troubleshoot-branch",
  "type": "branch",
  "title": "Diagnosticar falhas em varreduras CodeQL e SARIF",
  "prompt": "Dois jobs falharam durante a noite no monorepo de robótica. Escolha a ação diagnóstica que corrige cada causa raiz sem enfraquecer a cobertura de segurança.",
  "trademark": "Simulação no navegador baseada na documentação do GitHub. GitHub, CodeQL e GitHub Advanced Security são marcas registradas da GitHub, Inc. A OpenCert Academy não é afiliada nem endossada pelo GitHub.",
  "start": "step1",
  "nodes": {
    "step1": {
      "prompt": "O job CodeQL em C++ falha durante analyze com: 'Error: No source code was seen during the build.' Olhando o YAML, actions/cache restaura o diretório ./build antes da execução de cmake --build build. Qual é a correção correta?",
      "choices": [
        {
          "label": "Remover o cache de objetos em ./build (ou passar --clean-first) para que cada unidade de tradução C++ seja compilada enquanto o CodeQL rastreia",
          "next": "step2",
          "verdict": "best",
          "outcome": "Rastreamento do compilador restaurado",
          "explain": "O CodeQL observa chamadas do compilador entre init e analyze. Arquivos objeto em cache pulam a compilação, produzindo um banco de dados vazio."
        },
        {
          "label": "Mudar o ramo C++ da matriz para build-mode: autobuild mantendo o cache de ./build habilitado",
          "verdict": "avoid",
          "outcome": "A falha persiste",
          "explain": "Mesmo o autobuild falha ou perde arquivos se arquivos objeto pré-existentes impedirem a execução do compilador, e sinalizadores CMake personalizados ainda exigem comandos manuais."
        },
        {
          "label": "Adicionar continue-on-error: true em github/codeql-action/analyze@v3",
          "verdict": "avoid",
          "outcome": "Ponto cego silencioso",
          "explain": "Ignorar erros do analyze oculta o banco de dados vazio e deixa a base de código C++ sem verificação."
        }
      ]
    },
    "step2": {
      "prompt": "Em seguida, uma etapa de scanner de contêineres de terceiros envia um arquivo SARIF não compactado de 38 MB via REST API e recebe HTTP 413 (SARIF file is too large). O que você deve alterar primeiro?",
      "choices": [
        {
          "label": "Compactar com gzip e codificar em base64 o payload SARIF (ou usar github/codeql-action/upload-sarif@v3), e dividir componentes superdimensionados por category distinto",
          "verdict": "best",
          "outcome": "Payload aceito abaixo do limite de 10 MB gzip",
          "explain": "O GitHub aplica um limite de 10 MB para envios SARIF compactados com gzip. Compactar JSON normalmente reduz 38 MB para menos de 4 MB, e dividir por category mantém as execuções abaixo de 5.000 resultados armazenados."
        },
        {
          "label": "Deixar o SARIF sem compactação e aumentar o timeout-minutes do job de workflow para 120",
          "verdict": "avoid",
          "outcome": "HTTP 413 continua",
          "explain": "Configurações de timeout não alteram o limite de payload de 10 MB compactado com gzip."
        },
        {
          "label": "Truncar cegamente o array JSON para as primeiras 100 entradas independentemente da severidade",
          "verdict": "avoid",
          "outcome": "Alertas críticos descartados",
          "explain": "Truncamento arbitrário descarta descobertas de alta severidade. Use gzip primeiro e depois delimite execuções por componente ou severidade."
        }
      ]
    }
  }
}
```

:::exam-lens Diferenciando erros de extração de banco de dados vs. avaliação de consultas
No GH-500, distinga **falhas de extração** (`No source code was seen during the build`, falhas de `autobuild`, arquivos `.o` em cache, SDKs ausentes) de **falhas de avaliação de consultas ou envio** (`OutOfMemoryError`, timeout, `413 Payload Too Large` acima de 10 MB compactado com gzip, `403` sem `security-events: write`). Erros de extração são corrigidos entre `init` e `analyze` (build limpo, modo `manual`, dependências de SO); erros de avaliação e envio são corrigidos por dimensionamento de runner, `ram`/`threads`, `paths-ignore`, compactação gzip e `permissions` do job.
:::

## Checklist de diagnóstico para falhas recorrentes de CodeQL e SARIF

Quando um repositório começa a falhar de forma intermitente entre pull requests, analise os logs do workflow em sequência em vez de aumentar timeouts às cegas.

| Sintoma nos logs do workflow | Causa raiz provável | Remediação direcionada |
|---|---|---|
| `No source code was seen during the build` | O compilador pulou arquivos-fonte ou o cache de build restaurou artefatos `.o` | Desabilite o cache de objetos durante execuções do CodeQL ou execute um comando de build limpo entre `init` e `analyze` |
| `Error: CodeQL database creation timed out` | Diretórios gerados não filtrados, pacotes de terceiros ou CPU insuficiente no runner | Adicione entradas `paths-ignore` em `codeql-config.yml` e divida as linguagens em jobs paralelos de matriz |
| `java.lang.OutOfMemoryError` durante `analyze` | Alocação padrão de RAM esgotada ao avaliar consultas profundas de fluxo de dados | Migre para um runner maior e passe valores explícitos de `ram` e `threads` para `github/codeql-action/init@v3` |
| HTTP `413` ou `Too many results` no envio | Payload SARIF sem compactação acima do limite de 10 MB em gzip ou mais de 5.000 descobertas | Compacte os payloads com gzip via `upload-sarif@v3` e atribua tags `category` distintas por scanner ou módulo |
| HTTP `403 Resource not accessible by integration` | Escopo de token ausente no workflow ou regra de branch restrita | Conceda `security-events: write` (e `contents: read`) no nível do job e verifique `actions: read` para repositórios privados |

Registrar a versão da CLI do CodeQL, a memória do runner e o tamanho do banco de dados em cada varredura agendada cria uma linha de base confiável para que regressões de desempenho apareçam imediatamente após uma atualização de compilador, incremento de pacote de consultas ou importação de um novo pacote no monorepo.

:::predict Preveja antes de verificar: seu repositório usa `build-mode: manual` para Java com `mvn test-compile`, e o workflow falha com `Java heap space` durante a etapa **Perform CodeQL Analysis** (`analyze@v3`), não durante a compilação Maven. Qual configuração resolve a falha?
Ajustar **`ram`** (e migrar para um runner com mais memória, além de `paths-ignore` para fontes gerados) em `init@v3` e `analyze@v3`. Como o Maven já foi concluído com sucesso, o banco de dados CodeQL foi criado; o erro de falta de memória ocorreu dentro do avaliador de consultas CodeQL durante `analyze@v3`.
:::

Retornando ao monorepo de robótica, remover o cache obsoleto de arquivos objeto com `--clean-first`, atualizar os runners de JavaScript/C++ com `ram: 24576` explícito e regras `paths-ignore` para arquivos gerados, e deixar `upload-sarif@v3` compactar com gzip as descobertas de terceiros elimina todas as três falhas noturnas sem sacrificar a cobertura.
