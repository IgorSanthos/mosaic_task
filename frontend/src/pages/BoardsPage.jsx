// ← Página principal (lista de boards)
import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import "./BoardPage.css";

function BoardsPage() {
  const [boards, setBoards] = useState([]); // ✅ inicialização segura
  const [newTitle, setNewTitle] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(null);

  // 🔹 Buscar todos os boards
  const fetchBoards = async () => {
    try {
      setLoading(true);
      setError(null);

      const res = await fetch("http://localhost:8080/api/boards");
      if (!res.ok) throw new Error(`Erro ao buscar boards (${res.status})`);

      const data = await res.json();
      const arr = Array.isArray(data) ? data : [];
      arr.sort((a, b) => (a.id ?? 0) - (b.id ?? 0));

      setBoards(arr);
    } catch (err) {
      console.error("Erro ao carregar boards:", err);
      setError("Erro ao carregar boards.");
    } finally {
      setLoading(false);
    }
  };

  // 🔹 Criar novo board
  const handleCreate = async (e) => {
    e.preventDefault();
    if (!newTitle.trim()) return;
    try {
      const res = await fetch("http://localhost:8080/api/boards", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ title: newTitle }),
      });

      if (!res.ok) throw new Error(`Erro ao criar board (${res.status})`);
      setNewTitle("");
      fetchBoards();
    } catch (err) {
      console.error("Erro ao criar board:", err);
      alert("Erro ao criar novo board.");
    }
  };

  // 🔹 Excluir board
  const handleDelete = async (id) => {
    if (!confirm("Tem certeza que deseja excluir este board?")) return;
    try {
      const res = await fetch(`http://localhost:8080/api/boards/${id}`, {
        method: "DELETE",
      });
      if (!res.ok) throw new Error(`Erro ao excluir board (${res.status})`);
      fetchBoards();
    } catch (err) {
      console.error("Erro ao excluir board:", err);
      alert("Erro ao excluir board.");
    }
  };

  // 🔹 Carregar boards na montagem
  useEffect(() => {
    fetchBoards();
  }, []);

  return (
    <div className="boards-page">
      <form onSubmit={handleCreate} className="board-form">
        <input
          type="text"
          value={newTitle}
          onChange={(e) => setNewTitle(e.target.value)}
          placeholder="Nome do novo board..."
        />
        <button type="submit" className="plus-btn"></button>
      </form>

      {loading && <p>Carregando boards...</p>}
      {error && <p className="error-message">{error}</p>}

      <div className="boards-container">
        {boards.length === 0 && !loading ? (
          <p className="empty-state-message">Nenhum board criado ainda.</p>
        ) : (
          boards.map((board) => (
            <div key={board.id} className="board-item">
              <Link to={`/board/${board.id}`}>
                <h3>{board.title || `Board #${board.id}`}</h3>
              </Link>
              <button
                className="delete-btn"
                onClick={() => handleDelete(board.id)}
                title="Excluir board"
              >
              </button>
            </div>
          ))
        )}
      </div>
    </div>
  );
}

export default BoardsPage;
