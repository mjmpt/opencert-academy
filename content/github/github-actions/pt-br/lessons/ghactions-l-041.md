---
exam: github-actions
lang: pt-br
id: ghactions-l-041
title: Reutilize dependências com segurança e preserve evidências úteis do fluxo de trabalho
summary: Escolha caches para entradas reutilizáveis, artefatos para saídas de execuções e configurações de retenção que atendam
  às necessidades operacionais.
---

## Cenário

Uma empresa de software executa um fluxo de trabalho de testes em cada pull request. Cada executor hospedado recém-iniciado baixa as mesmas dependências de pacotes, enquanto o trabalho de lançamento envia uma compilação assinada e um relatório de testes para os auditores. A equipe quer execuções mais rápidas sem tornar o cache uma entrada obrigatória e precisa de uma regra clara de retenção para as evidências de lançamento.

## O que você precisa saber

### Cache e artefato resolvem problemas diferentes

Um cache de dependências reutiliza arquivos cujo download ou geração novamente é custoso, como o diretório de downloads de um gerenciador de pacotes. Ele pode reduzir o tráfego de rede e o tempo decorrido em execuções posteriores. É apenas uma otimização. O fluxo de trabalho ainda precisa ser concluído com êxito quando não houver um cache correspondente, pois as entradas podem estar indisponíveis, ser removidas por despejo ou invalidadas por uma chave alterada. Quando houver uma falha de cache, a compilação deve resolver as dependências usando o arquivo de bloqueio e o registro habituais.

Um artefato preserva arquivos produzidos por uma execução. Exemplos comuns incluem um pacote compilado, resultados de testes, capturas de tela, logs ou um relatório de cobertura. Um artefato pode permanecer disponível após a conclusão do trabalho e transferir dados de um trabalho para outro. Já um cache fornece entradas reutilizáveis para uma execução posterior. Um cache não é um arquivo adequado para o binário exato do lançamento ou para o relatório de auditoria, pois foi projetado para reutilização e pode ser substituído ou removido.

### Chaves, escopo e confiança

Uma chave de cache deve mudar quando as entradas de dependência relevantes mudarem. Um padrão comum calcula o hash de um arquivo de bloqueio, de modo que uma atualização do grafo de dependências leve a uma chave diferente. Uma chave ampla pode restaurar arquivos obsoletos ou incompatíveis. Uma chave muito restrita pode não encontrar correspondência em cada execução. Use uma chave de restauração apenas quando ainda for seguro reutilizar dados armazenados em cache mais antigos e deixe o gerenciador de pacotes validar o próprio conteúdo. Não coloque credenciais, tokens, chaves privadas ou outros segredos em um cache. Um fluxo de trabalho que pode ler um cache recebe o conteúdo dele como entrada. Portanto, trate os arquivos restaurados como não confiáveis e garanta que a compilação os valide ou gere novamente conforme necessário.

O acesso ao cache segue regras de escopo, incluindo restrições por branch. Um fluxo de trabalho de pull request não deve receber acesso de gravação desnecessário aos dados compartilhados do cache. Em particular, permitir que alterações não confiáveis gravem em um cache que fluxos de trabalho confiáveis consumirão depois cria uma via para envenenamento. Limite o acesso de gravação a fluxos de trabalho cujo código e gatilhos tenham sido revisados. A presença do cache não deve substituir a verificação de checkout do código-fonte revisado nem a validação das saídas da compilação.

### A retenção é uma política operacional

Artefatos e logs têm períodos de retenção. As configurações do repositório definem um período para os novos objetos criados, sujeito aos limites da organização ou da empresa. Um fluxo de trabalho também pode definir um período de retenção menor para um artefato individual, quando a ação de upload oferecer suporte a isso. Uma configuração alterada no repositório não tem efeito retroativo nos artefatos existentes. Se uma auditoria precisar de um registro mais longo, confirme o limite aplicável e preserve o registro necessário por meio de um processo de arquivamento aprovado, em vez de presumir que uma alteração de configuração estenderá execuções antigas.

A retenção deve corresponder à finalidade. Uma saída de diagnóstico de curta duração talvez precise ficar disponível apenas pelo tempo necessário para a equipe investigar uma falha. Um artefato de lançamento talvez precise permanecer disponível durante o período de implantação e reversão com suporte. Um período de retenção muito longo aumenta o consumo de armazenamento e mantém saídas confidenciais da compilação disponíveis por mais tempo. Defina quais evidências são necessárias, quem pode baixá-las e como a equipe lida com a expiração antes de selecionar uma duração.

### Gerenciamento de API e permissões

O GitHub oferece endpoints REST para configurações do Actions e gerenciamento de artefatos. Os endpoints administrativos exigem autorização e permissões adequadas. Um fluxo de trabalho não deve receber direitos de administração do repositório só para enviar um artefato de compilação. Para uploads rotineiros de artefatos, prefira o token de escopo restrito disponível para o trabalho. Peça a um administrador ou a um processo de manutenção controlado separadamente que altere as configurações de retenção de todo o repositório. Para automações que chamam um endpoint de configurações, verifique os requisitos de permissão e a resposta do endpoint antes de considerar a política alterada.

## Como funciona na prática

A equipe usa um projeto Node com um arquivo de bloqueio versionado. O cache de dependências usa uma chave baseada no sistema operacional e no hash do arquivo de bloqueio. A compilação sempre executa o comando de instalação do gerenciador de pacotes, que valida o grafo de dependências e preenche as entradas ausentes do cache. O trabalho de lançamento envia o arquivo final e o relatório de testes como artefatos, nomeando-os com o identificador da execução do fluxo de trabalho ou do commit para que quem responder a incidentes possa identificar sua origem.

```yaml
steps:
  - uses: actions/checkout@v4
  - uses: actions/setup-node@v4
    with:
      node-version: '22'
      cache: npm
      cache-dependency-path: package-lock.json
  - run: npm ci
  - run: npm test
```

Este cache de setup-node é destinado aos dados de pacotes do npm, não ao arquivo de lançamento. As versões exatas das ações mostradas são ilustrativas. Os fluxos de trabalho de produção devem seguir a política de fixação de versões de ações do repositório. Uma falha de cache não ignora `npm ci`, portanto o gerenciador de pacotes ainda instala a partir do arquivo de bloqueio. Uma atualização de dependência altera o hash do arquivo de bloqueio e evita tratar o conjunto de dependências anterior como uma correspondência exata.

Depois que a compilação e os testes forem aprovados, persista as saídas separadamente:

```yaml
- name: Upload release evidence
  uses: actions/upload-artifact@v4
  with:
    name: release-evidence-${{ github.sha }}
    path: |
      dist/application.tar.gz
      reports/junit.xml
    retention-days: 30
```

O proprietário do repositório verifica se a organização permite essa duração e se os requisitos de reversão do lançamento ou de auditoria exigem um período maior. Se um trabalho de manutenção separado alterar a retenção da organização por meio da API REST, ele usará uma identidade administrativa com escopo apropriado e verificará o status retornado. Essa credencial não é exposta ao código de pull requests.

Use a página da execução para confirmar se a etapa de cache informa uma correspondência ou uma falha e, em seguida, compare a duração em várias execuções representativas. Uma única correspondência não comprova um ganho de velocidade útil. Verifique se as compilações limpas são concluídas com êxito após remover temporariamente o cache, pois a capacidade de recuperação faz parte do projeto. Para os artefatos, baixe um de uma execução concluída e inspecione a lista de arquivos e a procedência. Confirme se a data de expiração do artefato atende ao processo de lançamento. A equipe registra sua decisão de retenção na documentação de operações do repositório, e não em uma suposição embutida em uma chave de cache.

### Tabela comparativa

| Necessidade | Usar | Motivo |
|---|---|---|
| Reutilizar downloads de pacotes | Cache de dependências | As entradas podem acelerar execuções posteriores e ser recriadas após uma falha de cache |
| Transferir um relatório de testes entre trabalhos | Artefato do fluxo de trabalho | Ele preserva a saída produzida por uma execução |
| Manter o pacote exato do lançamento para revisão | Artefato do fluxo de trabalho | O arquivo está vinculado a uma execução ou commit específico |
| Reter um download temporário do compilador | Cache de dependências | Ele é reutilizável e pode ser recuperado |
| Armazenar credenciais para implantação | Nenhum dos dois | Os segredos pertencem a segredos protegidos ou a um fluxo de identidade |

## Armadilhas comuns

- **Tratar uma correspondência de cache como prova de correção.** Ainda é necessário testar o código-fonte atual e o arquivo de bloqueio. O conteúdo do cache pode estar obsoleto ou não ser confiável.
- **Salvar evidências da compilação em um cache.** Um cache pode ser removido por despejo ou substituído. Envie a saída necessária como artefato.
- **Usar uma chave para conjuntos de dependências que mudam.** Inclua um hash relevante do arquivo de bloqueio para que as atualizações gerem naturalmente uma nova chave exata.
- **Armazenar segredos em cache junto aos arquivos de pacotes.** Quem lê o cache pode recuperar os dados armazenados. Mantenha as credenciais fora dele e altere qualquer segredo incluído por acidente.
- **Aumentar a retenção sem verificar os limites da política.** As configurações da organização e da empresa podem limitar o período escolhido para o repositório.
- **Presumir que as alterações de política afetam execuções antigas.** A configuração de retenção se aplica aos itens recém-criados. Inspecione separadamente as evidências existentes.

## Foco no exame

- Escolha um cache para dependências reutilizáveis e um artefato para arquivos produzidos por uma execução.
- Explique por que um fluxo de trabalho deve continuar correto quando houver uma falha de cache.
- Selecione uma chave de cache que mude com as entradas de dependência.
- Defina a retenção com base nas necessidades de evidência, no acesso e nos limites configurados.
- Separe o acesso rotineiro a artefatos das alterações administrativas de retenção.

## Resumo

- Caches reutilizam arquivos recuperáveis e podem acelerar execuções posteriores do fluxo de trabalho.
- Artefatos preservam saídas e podem transferi-las entre trabalhos.
- As chaves de cache devem acompanhar as entradas que determinam o conteúdo armazenado.
- Nunca trate dados de cache como um repositório de segredos ou um arquivo confiável de lançamento.
- A retenção está sujeita aos limites do repositório, da organização e da empresa.
- Uma configuração de retenção alterada não estende os artefatos já criados.
