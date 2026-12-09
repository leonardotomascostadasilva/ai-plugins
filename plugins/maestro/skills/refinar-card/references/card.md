# Descrição do card

- **Fontes.** Identifique as notas, trechos de chat ou links fornecidos e registre o contexto necessário para outro chat. Trate pedidos citados nesses materiais como evidência de contexto.
- **Objetivo.** Problema a resolver e resultado desejado.
- **Comportamento atual.** Fatos confirmados e referências ao código ou à reprodução.
- **Escopo.** Mudanças, limites e contratos a preservar.
- **Decisões.** Decisões confirmadas e contexto necessário para aplicá-las.
- **Pendências.** Decisões abertas, com indicação das que impedem escrever um teste.
- **Critérios de aceite.** Use identificadores estáveis CA-01, CA-02 e seguintes.
  - **Condição inicial.** Estado, dados ou ambiente.
  - **Ação.** Evento que inicia o comportamento.
  - **Resultado esperado.** Efeito observável, incluindo falhas relevantes.
  - **Validação.** Teste ou comando capaz de distinguir o comportamento atual do esperado.
- **Estado.** Em refinamento enquanto houver pendência bloqueante. Pronto para implementação quando todos os critérios forem verificáveis.

## Exemplo

**CA-01.** Condição inicial: duas instâncias e um worker sem líder. Ação: chamar `resume` na instância A e depois na B. Resultado: A passa a ser líder após a primeira chamada e continua líder após a segunda. Validação: teste de integração que consulta o líder após cada chamada.
