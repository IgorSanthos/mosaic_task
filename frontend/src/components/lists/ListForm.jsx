import { useState } from "react";

function ListForm({ isOpen, onClose, onListCreated, boardId }) {
  const [title, setTitle] = useState("");
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (e) => {
    e.preventDefault();
    const cleanTitle = title.trim();
    if (!cleanTitle) return;

    setLoading(true);
    try {
      const res = await fetch("http://localhost:8080/api/lists", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ board_id: Number(boardId), title: cleanTitle }),
      });

      if (!res.ok) throw new Error("Erro ao criar lista");

      if (onListCreated) {
        onListCreated();
        setTitle("");
        onClose();
      }
    } catch (err) {
      console.error("Erro ao criar lista:", err);
      alert("Erro ao criar lista."); // ou toast.error()
    } finally {
      setLoading(false);
    }
  };

  if (!isOpen) return null;

  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className="modal-content" onClick={(e) => e.stopPropagation()}>
        <h3>Criar Nova Lista</h3>
        <form onSubmit={handleSubmit} className="modal-form">
          <input
            type="text"
            placeholder="Nome da lista..."
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            autoFocus
            required
          />
          <div className="modal-actions">
            <button type="button" onClick={onClose} className="cancel-btn">Cancelar</button>
            <button type="submit" disabled={loading} className="save-btn">{loading ? 'Salvando...' : 'Salvar'}</button>
          </div>
        </form>
      </div>
    </div>
  );
}

export default ListForm;
