# Aviso de Privacidade

Versão {{VERSION}}. Este aviso vale a partir de {{VERSION}}.

> **Em resumo.** Este resumo ajuda na leitura do aviso. Ele não substitui o texto completo.
>
> - Coletamos **só o necessário** para a sua conta funcionar: o seu e-mail, uma forma protegida da sua senha, as suas configurações e o seu progresso nos estudos. Um nome de exibição é opcional.
> - **Não** pedimos gênero, data de nascimento, endereço, telefone, documentos de identidade nem dados de pagamento.
> - **Sem anúncios, sem rastreamento, sem cookies de análise, sem scripts de terceiros.** Não vendemos os seus dados, não os compartilhamos para publicidade e não os usamos para treinar modelos de IA.
> - Você pode **baixar** todos os seus dados e **excluir** a sua conta por conta própria, a qualquer momento, na página da conta.
> - Quando você aceita os Termos de Uso e este aviso, guardamos um **registro de consentimento à prova de adulteração**. Depois que você exclui a conta, ele é mantido **sem o seu e-mail** por até 5 anos, só para comprovar o que foi combinado se houver uma disputa legal (seção 3).
> - **Doações são opcionais.** Elas são pagas no Ko-fi, não neste site, e nunca vemos os dados do seu cartão ou da sua conta bancária (seção 3).
> - Este aviso foi escrito para atender à LGPD, ao GDPR da União Europeia e do Reino Unido e a leis semelhantes de outros países.

## 1. Quem é responsável pelos seus dados

O operador da OpenCert Academy é o **controlador** dos seus dados pessoais. O nome jurídico e o endereço postal do operador estão na seção 15.

Para qualquer dúvida ou solicitação sobre proteção de dados, escreva para **privacy@opencertacademy.com**. Este endereço é também o nosso canal de comunicação com os titulares e com a Autoridade Nacional de Proteção de Dados (ANPD), para os fins do art. 41 da LGPD.

## 2. O que este aviso cobre

Este aviso cobre o site da OpenCert Academy, a sua conta, os cursos e simulados, e os e-mails que enviamos a você. Ele não cobre os sites de fabricantes para os quais apontamos links (por exemplo páginas da Microsoft, da AWS ou da Cisco). Esses sites têm as suas próprias políticas de privacidade.

Se você decidir fazer uma doação, o pagamento acontece na nossa página do Ko-fi. O Ko-fi e o provedor de pagamento que você escolher lá (por exemplo Stripe ou PayPal) tratam esse pagamento conforme as políticas de privacidade deles.

## 3. Os dados pessoais que tratamos

| Categoria | O que exatamente | De onde vem |
|---|---|---|
| Dados da conta | E-mail (obrigatório). Senha, guardada só como hash Argon2id: nunca guardamos nem vemos a senha em si. Idioma preferido. Configuração de aparência (sistema, claro ou escuro). | Você, ao se cadastrar ou mudar configurações |
| Perfil opcional | Nome de exibição, se você quiser informar. Você pode deixá-lo em branco ou removê-lo a qualquer momento. | Você |
| Registro de consentimento | Cada aceite dos Termos de Uso e deste aviso: documento, versão, impressão digital SHA-256 do texto exato mostrado, idioma, data e hora (UTC), forma do aceite (por exemplo o formulário de cadastro), texto de identificação do navegador (primeiros 200 caracteres) e hashes com chave do seu endereço IP e do seu e-mail. Veja "O registro de consentimento" abaixo. A sua confirmação de que tem 16 anos ou mais (não guardamos a sua data de nascimento). | Você, no cadastro e ao aceitar uma nova versão |
| Dados de segurança | Segredo da verificação em duas etapas (guardado criptografado), códigos de recuperação (guardados como hash), contagem de tentativas de acesso com erro e horários de bloqueio, links de uso único para confirmação de e-mail e redefinição de senha (guardados como hash). | Gerados pela plataforma |
| Dados de sessão | Um identificador de sessão (guardado como hash), quando a sessão começou e foi usada pela última vez, e o texto de identificação do navegador (user-agent), para você ver e encerrar as suas sessões na página da conta. | O seu navegador |
| Dados de estudo | Aulas que você marca como concluídas. Simulados que você faz: as questões exibidas, as suas respostas, a sua nota e a nota por domínio, horários de início e fim. | O seu uso da plataforma |
| Relatos de problema | O texto que você escreve ao relatar um problema numa aula ou questão, com o item e o idioma. | Você |
| E-mails de serviço | Os e-mails que enviamos a você: confirmação de e-mail, redefinição de senha, avisos de segurança, aviso de inatividade. | Gerados pela plataforma |
| Dados técnicos | O seu endereço IP. Nós o usamos só em memória, como um hash curto, para limitar abusos (por exemplo, tentativas de acesso em excesso). Ele não é guardado de forma legível no banco de dados nem nos nossos registros; o registro de consentimento guarda só um hash com chave dele (veja abaixo). Os registros do servidor guardam só o método, o caminho da página, o código de resposta e a duração de cada requisição. | O seu dispositivo |
| Mensagens de contato | O que você envia pela página Contato: nome, endereço de e-mail, assunto escolhido na lista, título, mensagem, idioma da página e data. Se você estiver conectado ao enviar, a mensagem também fica vinculada à sua conta. | Você |
| Registros de doação | Se você doar pelo Ko-fi: o valor, a data e o nome, a mensagem e o endereço de e-mail que o Ko-fi repassa a quem recebe a doação. Nunca recebemos os dados do seu cartão ou da sua conta bancária. | Ko-fi, quando você doa |

### O registro de consentimento

Precisamos poder demonstrar que você aceitou os Termos de Uso e este aviso, qual versão e quando. Para isso mantemos um registro de consentimento:

- **O que ele guarda.** Uma entrada por documento a cada aceite (no cadastro, ou de novo depois que mudamos os documentos), e uma entrada por documento quando você exclui a conta ("retirado na exclusão"). Cada entrada tem os campos listados na tabela acima.
- **Sem IP nem e-mail legíveis.** O seu endereço IP e o seu e-mail ficam guardados só como **hashes com chave** (HMAC-SHA256 com uma chave secreta mantida só no nosso servidor). Um hash com chave não pode ser convertido de volta no endereço. Ele só permite verificar se um endereço informado corresponde, por exemplo se você, ou um juiz, perguntar sobre uma conta específica.
- **À prova de adulteração.** Só é possível acrescentar entradas. O banco de dados recusa alterações e exclusões, e cada entrada contém um hash da entrada anterior (uma cadeia de hashes). Qualquer edição, remoção ou troca de ordem posterior quebra a cadeia, e verificamos a cadeia regularmente.
- **Depois que você exclui a conta.** As entradas continuam, mas o vínculo com a sua conta é removido. Ficam só as versões dos documentos, as datas, a forma do aceite, o texto do navegador e os hashes com chave. Nós as guardamos por **5 anos após a exclusão da conta** (o prazo prescricional usual para ações de consumo) e depois as apagamos.
- **Por quê.** Para cumprir o nosso dever legal de comprovar o consentimento e o aceite (LGPD art. 8º, § 2º; GDPR art. 5(2) e 7(1)) e para o exercício regular de direitos em processo judicial, administrativo ou arbitral (LGPD art. 7º, II e VI, e art. 16, I; GDPR art. 6(1)(c) e (f), art. 17(3)(b) e (e)).
- **O seu acesso.** A página da sua conta lista os documentos que você aceitou, e o download dos seus dados inclui o registro completo.

### Verificação da senha em vazamentos conhecidos

Quando você escolhe uma senha, verificamos se ela aparece em vazamentos de dados conhecidos usando o serviço "Pwned Passwords" do Have I Been Pwned. Enviamos só os **5 primeiros caracteres de um hash SHA-1** da senha. A senha em si e o seu e-mail nunca são enviados, e o serviço não consegue descobrir a sua senha a partir desse prefixo.

## 4. Dados que não coletamos

- **Não** pedimos gênero, data de nascimento, endereço residencial, telefone, foto, documento de identidade nem dados de pagamento.
- **Não** tratamos dados pessoais sensíveis (como saúde, religião, origem racial ou étnica, opinião política, vida sexual ou dados biométricos). Não coloque esse tipo de informação no seu nome de exibição nem em relatos de problema.
- **Não** usamos rastreadores de publicidade, de análise ou de redes sociais, pixels, impressão digital de navegador (fingerprinting) nem scripts de terceiros.
- **Não** vendemos nem alugamos dados pessoais, e não os compartilhamos para publicidade comportamental.
- **Não** usamos os seus dados pessoais para treinar modelos de inteligência artificial.

Se um dia quisermos coletar mais dados, por exemplo para certificados pagos, atualizaremos este aviso antes e explicaremos o que muda e por quê.

## 5. Por que usamos os seus dados, e a base legal

| Finalidade | Dados usados | Base legal na LGPD | Base legal no GDPR |
|---|---|---|---|
| Criar e manter a sua conta, exibir os cursos, salvar o seu progresso e os simulados | Dados da conta, do perfil, de estudo e de sessão | Execução de contrato, art. 7º, V | Execução de contrato, art. 6(1)(b) |
| Enviar e-mails de serviço (confirmação, redefinição de senha, avisos de segurança) | E-mail, e-mails de serviço | Execução de contrato, art. 7º, V | Execução de contrato, art. 6(1)(b) |
| Manter as contas e o serviço seguros: proteção de acesso, duas etapas, verificação de vazamentos, limites contra abuso, registros | Dados de segurança, de sessão e técnicos | Legítimo interesse, art. 7º, IX, e execução de contrato | Interesses legítimos (um serviço seguro para todos), art. 6(1)(f) |
| Guardar a prova de quais termos e aviso você aceitou, também após a exclusão | Registro de consentimento | Cumprimento de obrigação legal, art. 7º, II, com o art. 8º, § 2º; exercício regular de direitos em processo judicial, administrativo ou arbitral, art. 7º, VI; conservação pelo art. 16, I | Obrigação legal de demonstrar o consentimento, art. 6(1)(c) com os arts. 5(2) e 7(1); interesses legítimos em constituir e defender direitos em ações, art. 6(1)(f) |
| Aplicar as regras de retenção (contas não confirmadas ou sem uso, aviso de inatividade) | E-mail, datas da conta e de uso | Término do tratamento, arts. 15 e 16 | Obrigação legal de limitação da conservação, art. 6(1)(c) com art. 5(1)(e) |
| Tratar relatos de problema e melhorar o conteúdo | Relatos de problema | Legítimo interesse, art. 7º, IX | Interesses legítimos (conteúdo preciso), art. 6(1)(f) |
| Responder às suas solicitações e cumprir deveres legais | Os dados necessários para a solicitação | Cumprimento de obrigação legal ou regulatória, art. 7º, II | Obrigação legal, art. 6(1)(c) |
| Responder às mensagens enviadas pela página Contato | Mensagens de contato | Legítimo interesse, art. 7º, IX | Interesses legítimos (responder a quem nos escreve), art. 6(1)(f) |
| Manter registros contábeis das doações e agradecer a quem doa | Registros de doação | Cumprimento de obrigação legal ou regulatória, art. 7º, II; legítimo interesse, art. 7º, IX | Obrigação legal de manter registros contábeis e fiscais, art. 6(1)(c); interesses legítimos para agradecer, art. 6(1)(f) |

Quando usamos o legítimo interesse, verificamos que ele não se sobrepõe aos seus direitos. Você pode se opor a qualquer momento (seção 10).

## 6. Cookies e armazenamento no navegador

Usamos só cookies próprios, necessários para o site funcionar ou para lembrar uma escolha sua. Nenhum deles rastreia você, e nenhum é compartilhado com ninguém. Por isso não exibimos um banner de cookies.

| Cookie | Finalidade | Duração |
|---|---|---|
| `oca_session` (`__Host-oca_session` em produção) | Mantém você conectado | 30 dias, ou até você sair |
| `oca_csrf` (`__Host-oca_csrf` em produção) | Protege os formulários contra falsificação de solicitação entre sites | Até você fechar o navegador |
| `lang` | Lembra o idioma escolhido | 1 ano |
| `oca_theme` | Lembra a aparência escolhida (sistema, claro ou escuro) | 1 ano |

Se você estiver conectado, o idioma e a aparência também ficam salvos na sua conta, e por isso acompanham você em outros dispositivos.

O site também guarda dois pequenos itens no armazenamento local do seu navegador. Eles ficam no seu dispositivo, nunca são enviados para nós, e você pode removê-los a qualquer momento com "Limpar dados deste dispositivo" na página da sua conta, ou nas configurações do navegador.

| Item | Finalidade | Duração |
|---|---|---|
| `oca:sim:<id>` | Guarda suas respostas de um simulado não concluído, para que recarregar a página ou fechar a aba não apague nada | Até você enviar o simulado, e no máximo 2 dias |
| `oca:support` | Lembra quando você fechou o lembrete de doação e há quanto tempo você está lendo, para que o lembrete apareça raramente | Até você limpar |

## 7. Quem recebe os seus dados

Não vendemos nem entregamos os seus dados a ninguém para uso próprio. Usamos poucos prestadores de serviço (**operadores**, na LGPD), que tratam os dados só conforme as nossas instruções e sob um contrato de tratamento de dados:

| Tipo de prestador | O que tratam | Por quê |
|---|---|---|
| Provedor de hospedagem (servidor virtual) | Todos os dados guardados pela plataforma | Para a plataforma funcionar |
| Rede de entrega de conteúdo e segurança (Cloudflare) | Endereço IP e dados da requisição, em trânsito | Para entregar as páginas rapidamente e bloquear ataques |
| Serviço de envio de e-mail (por exemplo Amazon SES) | E-mail e conteúdo da mensagem | Para enviar os e-mails de serviço |
| Have I Been Pwned | Só o prefixo de 5 caracteres do hash (não é dado pessoal) | Verificação de vazamento de senha |
| Provedor da caixa de e-mail da nossa equipe | Mensagens de contato encaminhadas à equipe | Para ler e responder à sua mensagem |

Os nomes e as localizações dos provedores de hospedagem e de e-mail serão informados aqui antes do lançamento público.

Também podemos revelar dados se a lei exigir, por exemplo para cumprir uma ordem judicial válida, e só na medida exigida. Se a plataforma for transferida para outro operador, avisaremos antes da transferência dos seus dados, e você poderá excluir a sua conta antes.

O Ko-fi não é um dos nossos prestadores de serviço. Quando você doa, o Ko-fi e o seu provedor de pagamento atuam como controladores independentes, conforme as políticas de privacidade deles. Recebemos apenas os dados da doação listados na seção 3.

## 8. Transferências internacionais

Alguns prestadores podem tratar dados fora do seu país, por exemplo nos Estados Unidos. Quando os dados saem do Brasil, do Espaço Econômico Europeu ou do Reino Unido, nós os protegemos com um dos instrumentos reconhecidos em lei: as cláusulas-padrão contratuais aprovadas pela ANPD, uma decisão de adequação (como o EU-US Data Privacy Framework, para prestadores certificados), as Cláusulas Contratuais Padrão da Comissão Europeia ou o Adendo de Transferência Internacional do Reino Unido. Você pode pedir uma cópia das garantias aplicáveis.

## 9. Por quanto tempo guardamos os seus dados

| Dados | Por quanto tempo |
|---|---|
| Conta, perfil, dados de estudo | Até você excluir a conta. A exclusão os remove do banco de dados ativo na hora. |
| Contas cujo e-mail nunca é confirmado | Excluídas automaticamente 30 dias após o cadastro |
| Contas sem uso por 24 meses | Enviamos um aviso por e-mail. A conta é excluída 30 dias após o aviso, a menos que você entre nela antes disso. |
| Registro de consentimento | Enquanto a conta existir e por 5 anos após a exclusão da conta, sem o vínculo com a conta (veja "O registro de consentimento" na seção 3) |
| Cópias de segurança (backups) | Sobrescritas em até 35 dias |
| Sessões | Até você sair, encerrar a sessão na página da conta ou passarem 30 dias. Sessões expiradas são apagadas automaticamente. |
| Links de uso único | 24 horas (confirmação de e-mail) ou 1 hora (redefinição de senha), inutilizados após o primeiro uso e apagados automaticamente quando expiram |
| Contadores de tentativas com erro | Zerados após um acesso bem-sucedido |
| Relatos de problema | Mantidos para cuidar do conteúdo. Quando você exclui a conta, o vínculo entre o relato e você é removido e fica só o texto. |
| Registros do servidor (sem endereço IP) | No máximo 30 dias |
| Dados de limite contra abuso (IP em hash) | Só em memória, por no máximo uma hora |
| Mensagens de contato | 12 meses após o envio, depois apagadas automaticamente |
| Registros de doação | Pelo tempo exigido pela legislação contábil e fiscal (muitas vezes até 10 anos) |

## 10. Os seus direitos

Pela LGPD (art. 18), você pode pedir a qualquer momento:

- **confirmação** de que tratamos os seus dados;
- **acesso** aos dados;
- **correção** de dados incompletos, inexatos ou desatualizados;
- **anonimização, bloqueio ou eliminação** de dados desnecessários, excessivos ou tratados em desconformidade com a lei;
- **portabilidade** dos dados para outro fornecedor de serviço;
- **eliminação** dos dados tratados com base no consentimento;
- **informação** sobre com quem compartilhamos os dados;
- **informação** sobre a possibilidade de não fornecer consentimento e as consequências;
- **revogação** do consentimento. Você pode encerrar o seu aceite dos Termos de Uso e deste aviso a qualquer momento excluindo a conta; o registro de consentimento passa a ter uma entrada "retirado na exclusão", como descrito na seção 3. Como o registro atende a uma obrigação legal e ao exercício regular de direitos, ele não é apagado a pedido durante o prazo de guarda, mas você sempre pode obter uma cópia;
- **oposição** a tratamentos feitos com base em outras hipóteses legais, se houver descumprimento da lei;
- **revisão** de decisões tomadas só com base em tratamento automatizado.

Se você estiver na União Europeia ou no Reino Unido, tem também os direitos do GDPR: acesso, retificação, apagamento, limitação, portabilidade, oposição e retirada do consentimento. Pela lei da **Califórnia**, você pode pedir para saber, apagar e corrigir os seus dados; não vendemos nem compartilhamos dados pessoais e nunca trataremos você de forma diferente por exercer os seus direitos.

**Faça você mesmo.** Na página da sua conta você pode baixar todos os seus dados em um arquivo JSON, mudar o nome e as configurações, encerrar sessões e excluir a conta.

**Ou escreva para nós** em privacy@opencertacademy.com. Respondemos em até 15 dias a pedidos de confirmação e acesso completos pela LGPD e em até um mês pelo GDPR. Podemos pedir que você confirme o pedido a partir do e-mail da conta, para que ninguém mais obtenha os seus dados.

**Autoridades.** No Brasil, a ANPD (gov.br/anpd). Na União Europeia, a autoridade de proteção de dados do seu país (lista em edpb.europa.eu). No Reino Unido, o ICO (ico.org.uk). Você pode procurar uma autoridade a qualquer momento, mas gostaríamos de ter a chance de resolver o problema antes.

## 11. Segurança

Protegemos os seus dados com medidas adequadas ao risco, entre elas: HTTPS em todo o site com HSTS; senhas com hash Argon2id e verificadas contra vazamentos conhecidos; verificação em duas etapas opcional; segredos de duas etapas guardados criptografados; tokens de sessão e de uso único guardados só como hash; proteção contra ataques entre sites; uma política de segurança de conteúdo rígida, sem scripts de terceiros; limites de tentativas e bloqueio de conta; registros mínimos, sem endereço IP; e um registro de consentimento que só aceita acréscimos, encadeado por hashes, que guarda IP e e-mail só como hashes com chave.

Nenhum sistema é perfeitamente seguro. Se um incidente de segurança puder causar risco ou dano relevante aos seus direitos, comunicaremos a ANPD no prazo que ela define (e a autoridade europeia em até 72 horas, quando aplicável) e avisaremos você sem demora, com orientações sobre o que fazer.

## 12. Crianças e adolescentes

A OpenCert Academy não é destinada a crianças. É preciso ter 16 anos ou mais para criar uma conta. Se soubermos que uma conta pertence a alguém mais novo, nós a excluiremos.

## 13. Decisões automatizadas

Não tomamos decisões sobre você baseadas só em tratamento automatizado que tenham efeitos jurídicos ou efeitos igualmente relevantes. As notas dos simulados são calculadas automaticamente, mas são apenas um retorno para os seus estudos.

## 14. Mudanças neste aviso

Atualizaremos este aviso quando o nosso tratamento de dados mudar ou quando a lei exigir. Se uma mudança for relevante, avisaremos por e-mail ou no site antes de ela valer. A versão e a data no topo mostram sempre qual aviso está em vigor.

## 15. Contato

- Privacidade e proteção de dados: privacy@opencertacademy.com
- Dúvidas gerais: legal@opencertacademy.com

O nome jurídico e o endereço postal do operador serão publicados nesta página antes do lançamento público.
