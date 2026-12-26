---
id: ghf-l-016
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-3.4
lang: pt-br
title: Escolha uma superfície de compartilhamento para código e documentação de projetos
summary: Compare Gists, Wikis de repositório e GitHub Pages quando uma equipe precisa compartilhar trechos de código, manter orientações de projeto
  ou publicar um site estático.
origin: ai-draft
sources:
- url: https://docs.github.com/en/get-started/writing-on-github/editing-and-sharing-content-with-gists/creating-gists
  title: Creating gists
  checked: '2026-12-13'
  expect:
  - Gists provide a simple way to share code snippets
- url: https://docs.github.com/en/communities/documenting-your-project-with-wikis/about-wikis
  title: About wikis
  checked: '2026-12-13'
  expect:
  - host documentation for your repository in a wiki
- url: https://docs.github.com/en/pages/getting-started-with-github-pages/about-github-pages
  title: What is GitHub Pages?
  checked: '2026-12-13'
  expect:
  - static site hosting service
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
Durante uma semana de lançamento, uma pequena fabricante de software recebe três solicitações. O suporte quer um exemplo curto de comando reproduzível, os engenheiros precisam de um guia duradouro sobre a arquitetura do serviço e o marketing quer um site público com informações sobre o produto e o status. A equipe precisa escolher um recurso de compartilhamento do GitHub para cada solicitação sem tratar uma URL pública como controle de acesso.
:::

## O que você precisa saber

### Gists compartilham arquivos específicos

Um Gist é adequado para um ou alguns trechos de código, anotações ou arquivos pequenos que se beneficiam de uma página fácil de compartilhar. O GitHub documenta que todo Gist é um repositório Git, portanto pode ser clonado e bifurcado. Isso permite manter o histórico de revisões e reutilizar o conteúdo sem transformá-lo em um repositório de projeto completo. Um engenheiro de suporte pode publicar uma reprodução mínima e, depois, atualizar o mesmo Gist conforme o exemplo muda.

O GitHub distingue Gists públicos e secretos. Gists públicos aparecem no Discover e ficam visíveis para outros usuários. Um Gist secreto não aparece ali, mas qualquer pessoa que saiba ou receba sua URL pode visualizá-lo. Portanto, “secreto” significa não listado, não privado. Não coloque credenciais, registros de clientes, descobertas de segurança ou código-fonte proprietário em um Gist secreto. Para material confidencial, use um repositório privado aprovado ou outro sistema controlado.

Um Gist não é um portal geral de documentação. Ele funciona bem para um exemplo pequeno e independente. É menos adequado para um manual mantido, com navegação, responsáveis e vários tópicos relacionados. Antes de compartilhar um exemplo de código, remova tokens e nomes de host internos, confira se os valores de exemplo são seguros e explique o ambiente esperado.

### Wikis mantêm orientações detalhadas do projeto junto ao repositório

Uma Wiki de repositório foi projetada para documentar aquele projeto. As equipes podem usá-la para instruções de uso, notas de design ou princípios que vão além do README. O README oferece uma orientação rápida; a Wiki pode conter material mais extenso. As páginas da Wiki usam edição e contribuição baseadas em Git, oferecendo aos mantenedores um local familiar para revisar o conhecimento compartilhado sobre o projeto.

Uma Wiki está associada ao seu repositório, deixando clara essa relação para os colaboradores que já trabalham nele. Essa associação não garante que as informações estejam atualizadas. Designe um responsável, revise as páginas operacionais após os lançamentos e inclua no README links para as páginas necessárias a um novo colaborador. Uma Wiki não é automaticamente um site de produto renderizado com uma arquitetura de informações personalizada. Considere uma estrutura de documentação separada ou um site no Pages quando o público e as necessidades de publicação forem diferentes dos colaboradores do repositório.

### Pages publica sites estáticos a partir do conteúdo do repositório

O GitHub Pages hospeda um site diretamente de um repositório. O serviço publica arquivos HTML, CSS e JavaScript e, opcionalmente, pode executar um processo de compilação. Isso permite criar um site de projeto, pessoal ou de organização. Uma equipe pode manter os arquivos-fonte sob controle de versão e usar um fluxo de trabalho de implantação para publicar um site estático gerado.

O Pages é destinado a conteúdo estático. O código executado no navegador pode tornar um site interativo, mas o Pages não executa uma aplicação no servidor nem fornece um banco de dados. Não projete um console privado de suporte ou um serviço que manipule credenciais como um site que use somente o Pages. Escolha um host de aplicações para o processamento no servidor. Verifique a visibilidade do repositório e as configurações de publicação do Pages antes de incluir material no site e confira o resultado publicado como visitante externo.

Os três recursos se sobrepõem porque todos podem expor informações relacionadas a um projeto. Decida com base no formato e no ciclo de vida do conteúdo: um trecho de código, um manual de projeto ou um site. Em todos os casos, use as permissões do repositório e o sistema de hospedagem adequado para proteger informações que não devem ser públicas.

## Como funciona na prática

A pessoa responsável pelo suporte tem um exemplo que mostra como chamar uma API pública. A pessoa responsável pela engenharia mantém o manual de implantação. O marketing mantém um site estático com notas de lançamento e links. Uma decisão prática de encaminhamento seria:

| Necessidade | Recurso adequado | Pergunta de revisão |
|---|---|---|
| Um exemplo específico ou arquivo pequeno | Gist | Todos os valores são seguros para compartilhar com qualquer pessoa que obtenha a URL? |
| Orientações detalhadas para colaboradores do repositório | Wiki | Quem é responsável pela precisão após cada lançamento? |
| Um site estático com navegação | GitHub Pages | O conteúdo é estático e a fonte de publicação foi definida intencionalmente? |

Para o exemplo de suporte, crie um Gist somente depois de substituir credenciais reais e identificadores de clientes por valores claramente fictícios. Selecione a visibilidade pública quando a descoberta ampla for apropriada. Selecione a visibilidade secreta somente quando uma URL não listada for suficiente; não a trate como uma barreira de autorização. Envie o link com uma breve explicação dos pré-requisitos testados.

Para o manual de implantação, adicione uma página à Wiki organizada pelas tarefas operacionais da equipe. Inclua um link para ela no README e informe no corpo a versão do lançamento ou a data da revisão. Peça a outra pessoa mantenedora que verifique os comandos em relação à implantação atual. Se uma alteração afetar um comando, atualize a Wiki na mesma janela de mudança que o código ou a nota de lançamento.

Para o site de marketing, armazene a fonte do site em um repositório e configure o Pages para publicar a ramificação pretendida ou a saída do fluxo de trabalho. Confira os links gerados, os recursos e o conteúdo na URL publicada. Um site estático ainda pode conter informações desatualizadas ou expostas por acidente, portanto a revisão da publicação continua necessária.

:::predict Uma equipe tem um exemplo pequeno e reutilizável, um manual interno de manutenção e um site público de documentação. Os três devem ser publicados em um Gist público?
Não. Um Gist pode servir para o exemplo compartilhável. Mantenha o manual em um espaço de projeto com acesso controlado e publique pelo Pages somente material público aprovado. Verifique o acesso separadamente em cada destino.
:::

```oca-lab
{
  "id": "ghf-016-review",
  "type": "branch",
  "title": "Escolher um destino para a documentação",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Os mantenedores precisam de um conjunto de páginas de referência editáveis associado ao projeto. O repositório tem Wikis habilitados. Qual opção atende à necessidade?",
      "choices": [
        {
          "label": "Use o Wiki do repositório e verifique quem pode lê-lo e editá-lo.",
          "verdict": "best",
          "outcome": "Os mantenedores têm um espaço de referência do projeto.",
          "explain": "Um Wiki pode organizar várias páginas relacionadas com navegação entre elas.",
          "next": "second"
        },
        {
          "label": "Coloque o manual inteiro em um trecho público sem relação com o projeto.",
          "verdict": "avoid",
          "outcome": "O manual sai do contexto pretendido para o projeto.",
          "explain": "Um trecho público não atende às necessidades declaradas de acesso e organização."
        }
      ]
    },
    "second": {
      "prompt": "Um guia de lançamento separado foi aprovado para o público. A equipe quer um site estático criado a partir do conteúdo do repositório. Qual serviço deve avaliar?",
      "choices": [
        {
          "label": "Use uma atribuição de issue para publicar o site estático.",
          "verdict": "avoid",
          "outcome": "A atribuição registra apenas a responsabilidade.",
          "explain": "Uma issue pode acompanhar a tarefa de publicação, mas não cria o site."
        },
        {
          "label": "Avalie o GitHub Pages e confira o site publicado como um leitor.",
          "verdict": "best",
          "outcome": "O guia de lançamento tem um caminho de publicação.",
          "explain": "O Pages serve conteúdo estático. Conferir a URL resultante verifica o que os leitores recebem."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- Tratar um Gist secreto como privado. Qualquer pessoa com a URL pode visualizá-lo, então use um local com controle de acesso real para conteúdo confidencial.
- Colocar um manual com várias páginas em trechos desconectados. Use a Wiki do repositório ou um site de documentação mantido com navegação.
- Esperar que o Pages execute código de backend. Publique nele recursos estáticos e hospede o comportamento do lado do servidor em outro lugar.
- Supor que a associação ao repositório mantém o conteúdo da Wiki atualizado. Designe um responsável e revise o conteúdo após mudanças relevantes.
- Publicar a saída gerada pelo Pages a partir de uma fonte não pretendida. Confirme a ramificação configurada ou o artefato do fluxo de trabalho antes de ativar a publicação.
- Compartilhar exemplos antes de remover segredos. Revise trechos e arquivos estáticos em busca de credenciais, dados de clientes e detalhes somente internos.

Antes de escolher, pergunte quem deve manter o material e como os leitores chegarão até ele. Um trecho de código muitas vezes começa em uma resposta do suporte e deve continuar pequeno o bastante para ser entendido sem uma apresentação do projeto. Uma página da Wiki é mais fácil de encontrar ao lado do código-fonte e pode crescer à medida que os mantenedores acrescentam procedimentos. Um site do Pages é mais adequado quando os leitores precisam de um ponto de entrada público deliberado, com navegação e apresentação consistente. Essas são distinções operacionais, não garantias de correção ou confidencialidade. Um link pode continuar acessível muito depois do chamado original, e um site público pode ser indexado ou copiado. Deixe explícito no conteúdo qual é o público pretendido, evite publicar informações que deveriam expirar e estabeleça um processo de revisão para o material que orienta o trabalho em produção. Se a documentação incluir um comando que altera a infraestrutura, exija o mesmo rigor de revisão aplicado a uma mudança de código. Se ela apenas explicar um conceito estável, uma revisão editorial mais simples pode bastar. Em ambos os casos, confira os links e exemplos após mudanças no recurso subjacente.
:::

:::exam-lens Foco da prova
- Associe um exemplo de código pequeno e fácil de compartilhar aos Gists.
- Diferencie um Gist secreto não listado de um recurso privado com controle de acesso.
- Identifique a Wiki de repositório como um local para documentação detalhada e específica do projeto.
- Reconheça o Pages como hospedagem de sites estáticos a partir do conteúdo do repositório.
- Selecione um recurso com base no tamanho do conteúdo, no público e no comportamento de publicação.
:::

## Resumo

- Gists são repositórios Git para compartilhar arquivos e trechos de código específicos.
- Gists públicos podem ser descobertos; Gists secretos podem ser acessados por qualquer pessoa com a URL.
- Wikis contêm documentação mais extensa associada a um repositório.
- Pages publica sites estáticos a partir dos arquivos do repositório, opcionalmente após uma compilação.
- Nenhuma dessas opções substitui controles de acesso para material confidencial.
