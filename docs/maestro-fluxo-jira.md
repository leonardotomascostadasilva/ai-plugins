# Maestro e Jira com coordenação em Go

O fluxo tem duas entradas. O refinamento produz um card que pode ser usado dias depois em outra sessão. A implementação começa pela chave ou pelo link do Jira e usa o card como referência para o plano, os testes e a revisão.

## Percurso de ponta a ponta

```mermaid
flowchart LR
    Contexto["Contexto fornecido · reunião, chat, ideia"] --> Refinar["Claude · refinar card"]
    Refinar --> Card["Card com critérios verificáveis"]
    Card --> Entrada["Claude Code · /maestro:maestro-mode implementar"]
    Entrada --> Discussao["Discussão da abordagem e aval humano"]
    Discussao --> TDD["Go + escritor · implementar com TDD"]
    TDD --> Revisao["Revisor independente + checks Go"]
    Revisao --> PR["Draft PR · MCP GitHub após autorização"]
    Revisao --> Local["Candidato local · se a sessão termina localmente"]
```

Use `/maestro:maestro-mode refinar` com notas, trechos de conversa ou um card existente. Na implementação, use `/maestro:maestro-mode implementar` com a descrição pronta ou uma chave Jira. Arquivos e evidências ficam locais. A execução completa chega ao draft após a revisão e a validação.

## Onde começa

No **Claude Code com o plugin Maestro ativo**, use `/maestro:maestro-mode` e diga o que quer fazer.

- `/maestro:maestro-mode refinar o card PROJ-123` encaminha para `refinar-card`. Também aceita uma ideia.
- `/maestro:maestro-mode implementar PROJ-123` encaminha para `implementar-card`. Pode ser uma sessão nova, mesmo dias depois do refinamento.
- Se você enviar só a chave ou o link, o roteador pergunta se quer refinar ou implementar.

As entradas diretas `/maestro:refinar-card` e `/maestro:implementar-card` continuam disponíveis.

Na implementação, o LLM lê o Jira e monta o registro inicial. O Go entra com `engineering run PROJECT RUN init --file CARD.md` e, se o escopo pedir investigação paralela, usa `engineering orchestrate PROJECT RUN investigate` após autorização para as chamadas ao provedor.

## Mapa completo

```mermaid
flowchart LR
    Entry["Claude Code · /maestro:maestro-mode"] --> Route{"Qual é a intenção?"}
    Route -->|Refinar| Refine["LLM · refinar-card"]
    Route -->|Implementar| Implement["LLM · implementar-card"]
    Route -->|Só chave ou link| Ask["Pergunta ao usuário"] --> Route
    Refine <-->|MCP Jira| Jira[("Card e comentários")]
    Jira <-->|MCP Jira| Implement
    Refine --> Card["Descrição pronta para outro chat"]
    Implement --> Investigate["Investigação local · Go pode acionar dois agentes"]
    Investigate --> Approval["Proposta e aval"]
    Approval --> Go["Go local · fila, TDD e revisão"]
    Go --> Evidence["Candidato verificado e evidências"]
    Evidence -->|Entrega local| Local["Resumo e texto do draft"]
    Evidence -->|Publicação autorizada| GitHub["LLM via MCP GitHub · draft e checks"]
```

O Jira pode ser substituído pelo texto do card em um ensaio local. Para envio remoto, o MCP GitHub precisa conseguir publicar o commit validado na branch e abrir o draft. Se faltar essa capacidade, a sessão termina com o candidato e o texto do draft locais.

## Refinar o card

```mermaid
flowchart TD
    A["Início no chat · /maestro:maestro-mode refinar"] --> B["LLM · skill refinar-card"]
    B --> C["Jira via MCP · card e comentários, quando disponível"]
    B --> D["Repositório · código e testes existentes"]
    C --> E["LLM · confirma fatos e apresenta decisões em aberto"]
    D --> E
    E --> F["Pessoa · decide pontos de comportamento"]
    F --> G{"Cada critério pode ser testado?"}
    G -- "Sim" --> H["Descrição pronta para implementação"]
    G -- "Pendência bloqueante" --> I["Descrição em refinamento"]
    H --> J["MCP Jira · criar ou atualizar se solicitado"]
    I --> J
    J --> K["Fim da sessão de refinamento"]
    classDef llm fill:#e9ddff,stroke:#6441a5,color:#201434
    class B,E llm
```

A descrição registra objetivo, comportamento atual, escopo, decisões e pendências. Cada critério numerado contém condição inicial, ação, resultado esperado e forma de validação. Quando o Jira estiver indisponível, a skill usa o texto fornecido e indica as lacunas. [Skill de refinamento](../plugins/maestro/skills/refinar-card/SKILL.md)

## Implementar o card

```mermaid
flowchart TD
    A["Início no chat · /maestro:maestro-mode implementar com chave ou link Jira"] --> B["LLM coordenador · lê card e comentários via MCP Jira"]
    B --> C["Go · registra especificação e inicia investigação"]
    C -- "Quando útil" --> D["LLM investigador · código e testes"]
    C -- "Quando útil" --> E["LLM investigador · riscos e contratos"]
    D --> F["LLM coordenador · propõe abordagem, arquivos e validação"]
    C -- "Mudança pequena" --> F
    E --> F
    F --> G{"Pessoa · aprova a abordagem?"}
    G -- "Revisar proposta" --> F
    G -- "Aprovada" --> H["Go · registra aprovação e reserva uma tarefa"]
    H --> I["LLM escritor · prepara apenas os testes autorizados"]
    I --> J{"Go · observou a falha esperada por critério?"}
    J -- "Sim" --> K["LLM escritor · implementa a correção em outra sessão"]
    J -- "Não" --> F
    K -- "Mudança de escopo" --> F
    K --> L["Go · executa os mesmos testes e confere os arquivos de teste"]
    L -- "Testes passam" --> M["Go · registra candidato e dispara revisão"]
    L -- "Falha ou teste alterado" --> F
    M --> N["LLM revisor · inspeciona diff, card e segurança"]
    N --> O["LLM coordenador · confere o parecer"]
    O --> P["Go · registra revisão válida e executa checks aprovados"]
    P -- "Correção no escopo aprovado" --> H
    P -- "Entrega local" --> V["Candidato e evidências locais"]
    P -- "Checks passam e publicação autorizada" --> Q["LLM coordenador via MCP GitHub · abre ou reutiliza draft"]
    Q --> R["MCP GitHub · lê checks do commit publicado"]
    R -- "Correção dentro do escopo aprovado" --> H
    R -- "Mudança de escopo" --> F
    classDef llm fill:#e9ddff,stroke:#6441a5,color:#201434
    classDef golang fill:#dbf2fd,stroke:#14739b,color:#122c3a
    class B,D,E,F,I,K,N,O,Q llm
    class C,H,J,L,M,P golang
```

**Roxo** indica onde o LLM interpreta, propõe, escreve ou revisa. **Azul** indica onde o Go controla tarefas, executa comandos ou confere evidências. A pessoa decide o escopo e se o aval também autoriza a publicação do draft.

## Componentes e evidências

| Componente | Responsabilidade | Evidência |
| --- | --- | --- |
| Skills Maestro | Conduzir refinamento, leitura do Jira, discussão, revisão do parecer e publicação autorizada. | Card verificável e draft com link Jira e resultados por CA. |
| Agentes LLM | Investigar em paralelo, escrever testes, corrigir código e emitir parecer independente. | Respostas dos investigadores e do revisor, além do diff. |
| Runtime Go | Despachar sessões, reservar tarefas, conferir a aprovação, rodar testes antes e depois da correção e validar o fingerprint do candidato. | `agents-investigate.json`, `tdd-TASK-ATTEMPT.json`, `agents-review.json` e os registros do scheduler. |
| Jira e GitHub | Jira guarda o contrato entre sessões. GitHub recebe o draft e informa checks do commit publicado. | Chave Jira, URL do PR e estado dos checks no SHA correspondente. |

A revisão inclui uma [adaptação defensiva da security-audit](../plugins/maestro/skills/security-audit/SKILL.md), inspirada na metodologia da [Cloudflare](https://github.com/cloudflare/security-audit-skill). O parecer registra a cobertura do diff, evidências, impacto e pendências.

O registro da execução fica em `.engineering/runs/<run>/`. O Go exige que o parecer corresponda à especificação e ao candidato atual. Uma correção cria um novo candidato para revisão e verificação. Se não houver checks remotos configurados, o coordenador registra esse estado e as evidências locais.

O Go já foi validado localmente com provedores simulados e execução real dos comandos de teste. A validação do percurso autenticado entre Jira, provedor, draft e CI ainda está pendente. [Fluxo operacional](../plugins/maestro/skills/implementar-card/references/fluxo.md) · [Cenários de aceitação](maestro-native-acceptance.md)
