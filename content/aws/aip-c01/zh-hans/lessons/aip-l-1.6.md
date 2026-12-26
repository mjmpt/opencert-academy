---
id: aip-l-1.6
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.6
lang: zh-hans
title: Amazon Bedrock 基础模型的提示工程基础
summary: 组织提示词组件、少样本示例、逐步推理、输出指示符、可复用模板和推理参数，以获得一致的模型输出。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-engineering-guidelines.html
  title: Prompt engineering concepts
  checked: 2026-12-06
  expect:
  - few-shot prompting
  - Prompt template
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/design-a-prompt.html
  title: Design a prompt
  checked: 2026-12-06
  expect:
  - Use output indicators
  - Control the model response
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-professional-01/ai-professional-01-domain1.html
  title: 'Content Domain 1: Foundation Model Integration, Data Management, and Compliance'
  checked: 2026-12-06
  expect:
  - chain-of-thought instruction patterns
  - output format specifications
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief 场景
一支财务运营团队在 Amazon Bedrock 上构建了一个工单分诊原型工具，用于对收到的客户邮件进行分类，并提取账户号码和日期。在早期测试中，基础模型返回的是冗长的会话式段落，而不是结构化字段；它会猜测团队分类体系中不存在的类别；并且当邮件中缺少日期时，它还会编造日期。开发人员尝试针对五封示例邮件随意调整措辞，结果在另一批工单上准确率反而下降。您需要使用结构化组件、明确的输出指示符、少样本示例、针对复杂工单的逐步推理、可复用模板，以及严格的测试划分来重新设计提示词，然后再调整推理参数。
:::

## 核心知识

### 提示词组件与指令位置

提示工程会优化发送给大语言模型（LLM）的文本输入，使模型能够在分类、摘要、问答和代码生成等任务中产生所需的输出。一个结构良好的提示词会根据您的用例和可用数据，组合一个或多个不同的组件：

- **任务或指令。** 明确告诉 LLM 要执行什么操作，例如用一句话总结文本，或将邮件归入指定类别。
- **任务背景。** 提供有关领域或输入来源的背景信息，例如说明该文本是客户评论或政策文档的摘录。
- **示范示例。** 成对的输入和输出示例，用于校准格式和决策边界。
- **输入文本。** 模型所处理的目标段落、记录或问题。

若要在 Amazon Bedrock LLM 上获得最佳效果，请编写简单、清晰且完整、能够消除歧义的指令。在分类任务中，应明确列出确切的候选标签，而不是抽象地要求模型“对文本进行分类”；如果没有明确的选项，模型往往会输出自由格式的摘要，而不是类别标签。请将问题、指令和答案选项放在提示词末尾，位于较长的上下文段落之后，以使模型专注于需要提取或决定的内容。

分隔符（例如 `\n`）同样会改变模型行为。对于通过原始 API 调用（而非 Playground）访问的 Anthropic Claude 模型，请使用 `\n\nHuman:` 和 `\n\nAssistant:` 换行分隔符包裹提示词。对于 Amazon Titan 文本模型，请在提示词末尾追加 `\n`，并用 `\n` 分隔分类选项，以便模型能够从列出的选项中干净地进行选择。由于 API 调用是无状态的，除非您在当前提示词中包含之前的交互内容，否则模型不会记住先前的提示词。

### 零样本与少样本提示及分隔符

当仅靠指令无法可靠地约束语气、模式或边界情况的行为时，请在提示词中添加成对的输入与期望输出示例。该技术称为**少样本提示**或上下文学习，其中每个“样本”就是一组成对的示范。

- **零样本提示。** 不包含任何输入输出示例。它使用的输入词元更少，当指令和标签明确无歧义时，适用于简单的情感分析或简单抽取。
- **少样本提示。** 在真实输入之前包含多组成对示例。对于文本分类等较简单的任务，通常 3 到 5 个示例即可满足要求；而对于没有上下文的问答等更难的任务，则需要更多示例。选择与真实世界输入语义相近的示例，可进一步提高效果。

为 Anthropic Claude 模型构建少样本提示时，请将每个示范包裹在 `<example></example>` 标签中，并使用 `H:` 和 `A:` 作为内部分隔符，而不是 `Human:` 和 `Assistant:`。对于真实查询，应省略最后的 `A:`，并以 `Assistant:` 结尾，使模型生成最终答案，而不会把示例与实时对话轮次混淆。

|| 技术 | 何时选择 | 关键格式实践 | 主要权衡 |
||---|---|---|---|
|| 零样本提示 | 具有明确指令和标签列表的简单任务 | 将指令和选项放在末尾 | 词元成本最低，但对细微格式的控制较弱 |
|| 少样本提示 | 边界模糊或输出风格严格 | 使用 3 到 5 个语义相近的示例；为 Claude 示例添加 `<example>` 标签并使用 `H:` 和 `A:` | 准确率和格式遵循度更高，但输入词元成本也更高 |
|| 思维链提示 | 多步算术、逻辑或复杂推理 | 要求 Titan “Think step-by-step”，或让 Claude 确认逐步推理 | 推理准确率更高，但输出词元数量和延迟增加 |
|| 输出指示符与默认值 | 结构化解析，或防止低置信度的幻觉 | 指定 XML 标签、长度限制以及回退内容，例如 `"I don't know."` | 下游解析可预测，但仍可能需要验证 |

### 思维链推理、输出指示符与默认值

当基础提示在复杂的多步任务上失效时，请指示模型逐步推导答案（即思维链指令模式）。对于 Amazon Titan 模型，加入短语 `Think step-by-step to come up with the right answer.`，可引导模型在给出最终结果之前列出中间计算过程。对于 Anthropic Claude 模型，明确要求模型逐步解决问题（例如 `Assistant: Can I think step-by-step?\nHuman: Yes, please do.\nAssistant:`），可促使其进行结构化的中间推理。

若要控制结构并防止幻觉：

- **使用输出指示符。** 在提示词中明确说明长度或格式约束，例如要求用一个短语概括、只输出一个年份，或指示其将值返回到 `<name></name>` 和 `<year></year>` XML 标签内。如果没有明确的输出指示符，模型默认会输出冗长的散文。
- **提供默认输出。** 告诉模型在缺乏信心或信息时应返回什么，例如当无法验证答案时回复 `"I don't know."`。这可以减少听起来很自信但实际错误的补全。
- **用修饰语进行细化。** 添加领域或输入规范（文本来源）、任务规范（确切目标）、标签描述（每个类别的定义）以及输出规范。当仅靠提示词细化无法阻止幻觉时，可以用检索增强生成（RAG）作为补充，或评估其他模型。

### 提示模板、泛化与推理参数

**提示模板**定义了一个可复用的配方，其中包含可替换的占位符，用双花括号（`{{ }}`）标记，用于指令、少样本示例、上下文和运行时输入。在替换运行时值时，请去掉花括号标记，使其不会出现在发送给模型的最终提示文本中。

为避免提示词过度拟合于少量熟悉的工单，请将样本数据集划分为两个子集：一个**开发**集，用于尝试提示词修改并观察响应变化；以及一个规模较小的**留出测试**集，仅用于在未见过的输入上验证最终候选提示词。

当提示结构已能良好泛化时，再调整推理参数以控制确定性和长度：

- **Temperature（0 到 1）。** 控制创造性。对于确定性的抽取和分类，请设置 `temperature = 0`（较低的值）；对于多样化或富有创造性的输出，则提高该值。
- **最大生成长度 / 最大新词元数。** 限制生成的词元数量，以节省成本，并防止在分类等简短任务中出现冗长的内容。
- **Top-p。** 按累积概率过滤候选词元；低于 `1.0` 的值会将选择限制在概率较高的词元中，从而使补全结果更加稳定。
- **结束词元 / 结束序列。** 当输出了指定的词元序列时停止生成。
- **模型专属参数。** Anthropic Claude 模型还添加了 `Top-k`，而 AI21 Labs Jurassic 模型则添加了存在惩罚、计数惩罚、频率惩罚和特殊词元惩罚。

## 实践运作方式

财务运营团队可以为其分诊提示模板实现一个可复用的 Python 构建器，该构建器结合了领域背景、`<example>` 少样本分隔符、明确的 XML 输出指示符、默认回退输出，以及位于提示词末尾的指令。

```python
PROMPT_TEMPLATE = """Human: You are assisting a financial operations team with ticket triage.
Analyze the customer email and extract the category, account identifier, and incident year.
Choose exactly one category from:
a) billing_dispute
b) card_replacement
c) account_access

If the year is not stated in the email, output unknown inside the <year></year> tag.
Return your answer strictly using <category></category>, <account></account>, and <year></year> tags.

Here are some examples.
<example>
H: My card was charged twice for order 8821 on account ACCT-402 in 2025.
A: <category>billing_dispute</category> <account>ACCT-402</account> <year>2025</year>
</example>
<example>
H: I lost my corporate debit card for account ACCT-915 and need a replacement shipped.
A: <category>card_replacement</category> <account>ACCT-915</account> <year>unknown</year>
</example>

Email text:
{{INPUT_EMAIL}}

Classify the email and extract the fields above.
Assistant:"""


def build_triage_prompt(email_text: str) -> str:
    clean_email = email_text.strip()
    return PROMPT_TEMPLATE.replace("{{INPUT_EMAIL}}", clean_email)


sample_email = "I cannot sign in to account ACCT-771 since my password reset failed in 2026."
rendered_prompt = build_triage_prompt(sample_email)
print(rendered_prompt)
```

请注意，`{{INPUT_EMAIL}}` 作为一个干净的模板占位符，会在调用前被替换；示例被隔离在 `<example>` 标签中，并使用 `H:` 和 `A:` 标记；选项则以 `\n` 分隔并明确列出；最终的任务指令位于底部，紧邻 `Assistant:` 之前。在推理阶段，团队会在其留出测试集上将此提示词与 `temperature = 0` 以及较低的最大词元上限搭配使用，然后才将该提示词投入生产。

:::predict 工单分类器输出了一段文字，而不是一个获准标签；其少样本示例使用的类别也与当前队列不同。提示词负责人应先修改什么？
列出允许的标签，直接定义分类任务，并将指令和选项放在工单文本之后。用类别一致且类似当前工单的示例替换不匹配的示例。段落式输出说明输出约定不够明确，而过时示例则传授了相互冲突的分类边界。先明确标签并测试零样本提示词；只有测试表明仍有案例含糊不清时，才添加少量相关示例。说明预期的输出格式，并规定证据不足时的回退方式，然后在下游路由前验证响应。类别不一致时增加示例数量只会强化错误决策并增加 token 成本。
:::

```oca-lab
{
  "id": "aip16-branch-01",
  "type": "branch",
  "title": "处理分类不确定的工单",
  "start": "labels",
  "nodes": {
    "labels": {
      "prompt": "某工单称用户无法登录，但未提供错误代码。分类器返回了一段文字。提示词负责人首先应怎么做？",
      "choices": [
        {
          "label": "要求对工单写一段更详细的描述。",
          "verdict": "avoid",
          "outcome": "响应仍可能不符合路由字段的要求。",
          "explain": "任务需要的是类别，而不是更多文字。"
        },
        {
          "label": "指定获准标签，并要求只输出一个标签。",
          "verdict": "best",
          "outcome": "响应有了明确的分类约定。",
          "explain": "明确选项可减少自由文本输出。",
          "next": "evidence"
        }
      ]
    },
    "evidence": {
      "prompt": "一个测试工单仍介于两个类别之间。现有示例使用的是旧队列。接下来应测试什么？",
      "choices": [
        {
          "label": "根据当前类别定义添加相关的成对示例。",
          "verdict": "best",
          "outcome": "模型看到的示例符合当前生效的分类边界。",
          "explain": "少样本示例应类似真实任务。"
        },
        {
          "label": "保留旧示例，再添加几个无关示例。",
          "verdict": "avoid",
          "outcome": "提示词仍在传授过时的分类边界。",
          "explain": "示例数量无法修复类别不匹配。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- **将指令放在较长的上下文段落之前。** 当密集文本紧随其后时，模型会失去对开头指令的关注。应将问题、指令和分类选项放在末尾。
- **在少样本示例中使用 `Human:` 和 `Assistant:`。** 在示范示例中重复主要的对话分隔符会混淆 Anthropic Claude 模型；应在 `<example></example>` 标签内使用 `H:` 和 `A:`。
- **省略明确的类别名称或输出指示符。** 要求模型“分类”或“总结”，却不指定类别名称、长度限制或 XML 标签，会产生不一致的散文。
- **在整个样本数据集上调优提示词。** 如果没有留出测试集，提示词修改就会过度拟合于开发示例，并在未见过的生产输入上失败。
- **在抽取任务中保留默认的较高 temperature。** 较高的 temperature 会引入不必要的随机性；当您需要可重复、确定性的字段时，请使用 `temperature = 0`。
:::

:::exam-lens 考试重点
- 掌握四个核心提示词组件（任务/指令、上下文、示范示例、输入文本），以及为何将指令和答案选项放在末尾能够提高准确率。
- 记住 Bedrock 指南中记录的特定模型格式规则：Claude 的 `\n\nHuman: ... \n\nAssistant:` 以及带有 `H:`/`A:` 的 `<example>` 标签；Titan 的末尾 `\n` 和以换行分隔的选项；以及无状态 API 调用要求在提示词中包含先前的轮次。
- 区分零样本与少样本提示（简单分类使用 3 到 5 个示例，语义相似的示例可获得更好的准确率），并了解思维链提示（“Think step-by-step”）如何改进复杂推理。
- 了解如何使用开发集和留出测试集验证泛化能力，并理解 Temperature、Top-p、最大新词元数、结束序列以及模型专属参数（Claude 的 `Top-k`，AI21 Jurassic 的惩罚项）各自控制什么。
:::

## 总结

- 有效的提示词结合了清晰的指令、相关的上下文、可选的示范示例和输入文本，并将指令放在末尾。
- 明确的输出指示符（例如 XML 标签或单短语限制）以及默认的回退答案，可以减少格式错误和低置信度的幻觉。
- 使用 3 到 5 个语义相似的示例进行少样本提示，无需对模型进行微调，即可校准分类和抽取。
- 思维链指令会促使模型在复杂的多步任务上逐步推理。
- 可复用的提示模板使用 `{{ }}` 占位符，在留出测试集上进行验证，并与经过调优的推理参数（例如较低的 temperature 和词元上限）搭配使用。
