---
id: cysa-l-2.4
exam: cysa
lang: pt-br
title: Tipos de controle, risco e programa de gerenciamento de vulnerabilidades
summary: Categorias e funções de controle, gerenciamento de patches e configurações, tratamento de riscos, exceções e gerenciamento da superfície de ataque.
---

## Cenário

Um novo gerente de conformidade pergunta por que alguns controles no registro são rotulados como “preventivos” e outros “detectivos”, por que a política de firewall é “técnica” e a política de uso aceitável é “gerencial”, e por que a administração assinou uma “aceitação de risco” para um sistema legado. Os rótulos importam porque orientam auditorias, orçamentos e ordem de trabalho. Esta lição apresenta o vocabulário de tipos de controle e tratamento de risco que a próxima lição aplicará a um programa de gerenciamento de vulnerabilidades.

## O que você precisa saber

### Categorias de controle

Controles de segurança são agrupados conforme quem ou o que os executa.

| Categoria | Significado | Exemplos |
| --- | --- | --- |
| Gerencial (administrativa) | Políticas, decisões de risco e governança | Política de segurança, avaliação de risco, análise de fabricante |
| Operacional | Práticas diárias realizadas por pessoas | Treinamento de conscientização, resposta a incidentes, guardas |
| Técnica | Implementada em hardware, software e configuração | Regras de firewall, MFA, criptografia, EDR |
| Física | Protege o ambiente físico | Fechaduras, crachás, câmeras, cercas |

O NIST SP 800-53 organiza seu catálogo em famílias de controle, como controle de acesso, auditoria e prestação de contas, gerenciamento de configuração, resposta a incidentes e avaliação de riscos. Muitas organizações mapeiam seus próprios controles para famílias desse tipo.

### Funções de controle

Um controle também tem uma finalidade:

| Função | Finalidade | Exemplo |
| --- | --- | --- |
| Preventiva | Impedir um evento antes que aconteça | Aplicação de patches, MFA, segmentação de rede |
| Detectiva | Identificar um evento enquanto ocorre ou depois | Alertas SIEM, IDS, revisão de logs, monitoramento da integridade dos arquivos |
| Corretiva | Reduzir danos e restaurar após um evento | Restaurar backup, recriar imagem, aplicar correção |
| Dissuasória | Desencorajar invasores | Banners de aviso, câmeras visíveis, avisos legais |
| Compensatória | Substituir o controle usual quando ele não é viável | Isolar sistema sem patch, monitoramento adicional |
| Diretiva | Orientar as ações das pessoas | Políticas, padrões, procedimentos |
| Reativa | Agir durante um incidente | Playbook de contenção |

Um único mecanismo pode ter várias funções. Um firewall impede conexões não autorizadas e as detecta por meio do registro de logs.

### Conceitos de risco

- **Risco** é a possibilidade de perda, combinação da probabilidade de uma ameaça explorar uma vulnerabilidade com o impacto. O NIST SP 800-30 descreve a avaliação de risco como identificação de ameaças, vulnerabilidades, probabilidade e impacto.
- **Risco inerente** existe antes dos controles. **Risco residual** permanece depois deles. **Apetite** e **tolerância a risco** expressam quanto a organização aceita.
- **Opções de resposta ao risco:**
  - **Mitigar (reduzir):** aplicar controles.
  - **Transferir (compartilhar):** seguro ou contrato transfere o impacto financeiro.
  - **Evitar:** interromper a atividade arriscada.
  - **Aceitar:** conviver conscientemente com o risco residual, mediante aprovação.
- **Registro de riscos.** Lista acompanhada de riscos com responsável, classificação, tratamento e data de revisão.
- **Termos quantitativos.** Expectativa de perda única (SLE) é o valor do ativo multiplicado pelo fator de exposição. Expectativa de perda anual (ALE) é a SLE multiplicada pela taxa anual de ocorrência. Se uma falha puder custar 200.000 em um evento e tiver 10% de chance anual, a ALE será 20.000. Um controle que custa 5.000 por ano é fácil de justificar.

### Gerenciamento de vulnerabilidades como processo de risco

Gerenciamento de vulnerabilidades é o ciclo contínuo de identificar, avaliar, tratar e relatar vulnerabilidades. Usa termos de risco: cada achado representa um risco a classificar e tratar com uma das opções acima.

### Outros termos relacionados ao objetivo

- **Gerenciamento da superfície de ataque.** Descoberta contínua de ativos expostos.
- **Zero-day.** Vulnerabilidade ainda sem correção do fabricante. Controles passam a priorizar detecção, controles compensatórios e resposta rápida.
- **Políticas, padrões e procedimentos.** A política declara a intenção, os padrões definem requisitos e os procedimentos indicam etapas.
- **Frameworks.** CIS Critical Security Controls fornece salvaguardas priorizadas. Muitas organizações usam esse recurso para decidir o que implementar primeiro.

## Como funciona na prática

Classifique e trate um achado real para aplicar o vocabulário.

**Achado:** Um servidor de arquivos legado executa um sistema operacional no fim de vida. Contém desenhos de engenharia, e sua substituição está planejada para o próximo ano.

**Etapa 1: classifique o risco.** Probabilidade: média, alcançável pela rede de engenharia e sem patches. Impacto: alto, por conter propriedade intelectual. Classificação: alta. Estimativa anual: valor do ativo de 500.000, fator de exposição de 0,4 e SLE de 200.000. Taxa anual de ocorrência de 0,25 resulta em ALE de 50.000.

**Etapa 2: escolha uma resposta.** Opções:

| Opção | Custo anual | Risco residual |
| --- | --- | --- |
| Aceitar | 0 | Alto, ALE 50.000 |
| Substituir agora | 120.000, pagamento único | Baixo |
| Isolar e monitorar (compensatório) | 8.000 | Médio, ALE reduzida para cerca de 10.000 |
| Transferir (seguro cibernético) | Prêmio de 15.000 | Impacto financeiro coberto, perda de dados permanece |

Você recomenda isolar e monitorar agora e substituir conforme o cronograma. Justifica-se gastar 8.000 para reduzir a ALE em 40.000.

**Etapa 3: registre os controles por tipo.**

```text
Control                                  Category    Function
Network isolation to 3 hosts             Technical   Preventive (compensating)
File integrity monitoring on shares      Technical   Detective
Weekly access review by data owner       Operational Detective
Decommission plan with date              Managerial  Corrective
Backup copy offline, restore test        Technical   Corrective
```

**Etapa 4: documente e aprove.** O registro de riscos informa o responsável (diretor de engenharia), tratamento (mitigar, provisório), classificação residual (média), próxima revisão (90 dias) e aprovador. Se o responsável optar por aceitar, o registro indicará a decisão, com data e assinatura.

**Etapa 5: meça.** Relate exceções abertas, sua duração e quantas expiraram. Uma exceção vencida sem decisão representa falha de governança.

### Controle ou resposta ao risco: como distinguir

Pergunte: “É algo que implementamos ou uma decisão que tomamos sobre um risco?”. Implementar MFA é um controle. Comprar seguro é transferir risco. Escrever uma política é um controle diretivo. Decidir, com aprovação, não implantar MFA em um sistema específico é aceitar o risco.

## Erros comuns

- **Confundir categoria e função do controle.** Técnico descreve como foi implementado; preventivo descreve o que faz. Um controle tem as duas classificações.
- **Chamar todo controle compensatório de equivalente.** Ele deve oferecer proteção comparável, o que precisa ser verificado.
- **Aceitar risco sem responsável.** A equipe de segurança não pode aceitar riscos de negócio em nome da empresa.
- **Tratar transferência de risco como remoção.** O seguro paga após uma perda. O incidente ainda ocorre.
- **Tratar números precisos como fatos.** Estimativas quantitativas são aproximadas. Documente as premissas.
- **Não definir data de revisão.** Os riscos mudam. Um registro sem revisão fica desatualizado.

## Foco do exame

- Classifique controles por categoria e função.
- Reconheça controles compensatórios e detectivos em um cenário.
- Escolha uma resposta ao risco, mitigar, transferir, evitar ou aceitar, e justifique.
- Calcule SLE e ALE a partir de valores fornecidos.
- Explique como o gerenciamento de vulnerabilidades usa conceitos de risco.

## Resumo

- Controles têm categoria (gerencial, operacional, técnica, física) e função (preventiva, detectiva, corretiva, dissuasória, compensatória, diretiva).
- Respostas ao risco incluem mitigar, transferir, evitar e aceitar. Registre-as com um responsável.
- Risco residual é o que permanece após os controles.
- SLE e ALE atribuem valores financeiros aproximados para comparar opções.
- Trate achados de vulnerabilidade como riscos a classificar, tratar e revisar.
