
# Desafio Fullstack - Quadro Kanban (Mosaic Task)

Este projeto é uma aplicação web completa no estilo de um quadro Kanban, similar ao Trello, desenvolvida como parte de um desafio técnico. A aplicação permite criar quadros, listas e cartões, além de mover os cartões entre as listas com uma funcionalidade de arrastar e soltar (drag and drop).

## 🚀 Instruções para Rodar o Projeto

Para executar este projeto localmente, você precisará ter o **Go (versão 1.18+)** e o **Node.js (versão 18+)** instalados.

### 1. Backend (API em Go)

O backend é responsável por fornecer a API REST para o frontend.

1.  Abra um terminal e navegue até a pasta do backend:
    ```sh
    cd backend
    ```

2.  Execute o servidor:
    ```sh
    go run .
    ```

3.  O servidor estará rodando em `http://localhost:8080`. Na primeira execução, ele criará um arquivo de banco de dados `mosaic_task.db` dentro da pasta `/backend`.

### 2. Frontend (Interface em React)

O frontend é a interface com a qual o usuário interage.

1.  Abra **outro** terminal e navegue até a pasta do frontend:
    ```sh
    cd frontend
    ```

2.  Instale as dependências do projeto:
    ```sh
    npm install
    ```

3.  Inicie o servidor de desenvolvimento:
    ```sh
    npm run dev
    ```

4.  Abra seu navegador e acesse `http://localhost:5173` para ver a aplicação.

---

## 🛠️ Decisões Técnicas

A seguir, uma breve explicação sobre as principais tecnologias e decisões de arquitetura tomadas no projeto.

### Backend (Go)

*   **Linguagem (Go):** Escolhi Go pela sua alta performance, simplicidade e excelente suporte para concorrência, o que a torna ideal para construir APIs rápidas e escaláveis. A compilação para um único binário também simplifica o processo de deploy.

*   **Roteador (`chi`):** Optei pelo `chi` como roteador HTTP. É uma biblioteca leve, rápida e idiomática que se integra perfeitamente com a biblioteca padrão do Go, sem adicionar complexidade desnecessária.

*   **Banco de Dados (`SQLite` com `sqlx`):**
    *   **SQLite:** Para um desafio técnico, o SQLite é uma escolha pragmática. Ele é um banco de dados *serverless* baseado em arquivo, o que elimina a necessidade de configurar um servidor de banco de dados externo e torna o projeto extremamente fácil de rodar.
    *   **`sqlx`:** Utilizei `sqlx` como uma extensão da biblioteca `database/sql` padrão. Ele simplifica a interação com o banco de dados, permitindo, por exemplo, escanear resultados de queries diretamente para structs, o que reduz significativamente o código boilerplate.

*   **Arquitetura:** A API foi projetada seguindo os princípios RESTful, garantindo uma separação clara de responsabilidades entre o cliente e o servidor. A implementação de um *graceful shutdown* demonstra uma preocupação com a robustez da aplicação em um ambiente de produção.

### Frontend (React)

*   **Framework (React com Vite):** React foi escolhido por sua popularidade e ecossistema robusto para a criação de interfaces de usuário interativas. O uso do **Vite** como ferramenta de build proporciona uma experiência de desenvolvimento extremamente rápida, com Hot Module Replacement (HMR) instantâneo.

*   **Drag and Drop (`@dnd-kit/core`):** Para a funcionalidade de arrastar e soltar, utilizei a biblioteca `@dnd-kit`. É uma solução moderna, performática e com foco em acessibilidade, sendo uma excelente alternativa a bibliotecas mais antigas.

*   **Estrutura de Componentes:** O projeto foi dividido em componentes lógicos e reutilizáveis (`BoardPage`, `ListItem`, `CardItem`, etc.), seguindo as melhores práticas do React para garantir um código mais limpo e de fácil manutenção.

---

## 🚧 Limitações Conhecidas e Melhorias Futuras

Embora o escopo principal do desafio tenha sido atendido, existem várias áreas para melhorias futuras.

### Limitações Atuais

*   **Autenticação e Autorização:** O sistema não possui um fluxo de login/cadastro de usuários. Todas as operações são públicas.
*   **Validação de Entrada:** A validação no backend é básica. Seria necessário adicionar regras mais complexas (ex: tamanho máximo de campos, formatos específicos).
*   **Feedback de Usuário:** O feedback de erros e carregamento, embora funcional, poderia ser mais sofisticado com o uso de componentes de UI mais ricos (ex: toasts para sucesso/erro, spinners mais visuais).
*   **Testes:** O projeto não possui testes automatizados (unitários, de integração ou e2e).

### Melhorias Futuras

*   **Gerenciamento de Estado Global:** Para aplicações maiores, a passagem de props (prop drilling) pode se tornar complexa. A implementação da **Context API** do React ou uma biblioteca como **Zustand** poderia centralizar o estado do board.
*   **Updates Otimistas (Optimistic Updates):** A experiência do usuário ao mover cartões poderia ser melhorada com updates otimistas, onde a UI é atualizada instantaneamente, antes da confirmação do backend.
*   **WebSockets:** Para uma colaboração em tempo real, a adição de WebSockets permitiria que múltiplos usuários vissem as atualizações no quadro instantaneamente.
*   **Dockerização:** Empacotar o frontend e o backend em contêineres Docker facilitaria o deploy e garantiria a consistência entre os ambientes de desenvolvimento e produção.
*   **Testes:** Adicionar uma suíte de testes completa para garantir a estabilidade e a qualidade do código.
