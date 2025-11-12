import { useState } from "react";
import "./CardStyle.css";

function CardForm({ listId, onCardCreated }) {
  const [showModal, setShowModal] = useState(false);
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [loading, setLoading] = useState(false);

  const handleCreate = async (e) => {
    e.preventDefault();
    const cleanTitle = title.trim();
    if (!cleanTitle) {
      alert("O título da tarefa não pode ficar vazio.");
      return;
    }

    try {
      setLoading(true);
      const res = await fetch("http://localhost:8080/api/cards", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ list_id: listId, title: cleanTitle, description }),
      });

      if (!res.ok) {
        const text = await res.text().catch(() => null);
        throw new Error(`Erro ao criar card (${res.status}) ${text || ""}`);
      }

      // opcional: pegar card criado a partir do body retornado
      // const created = await res.json();

      setTitle("");
      setDescription("");
      setShowModal(false);
      if (onCardCreated) onCardCreated();
    } catch (err) {
      console.error("Erro ao criar card:", err);
      alert("Erro ao criar card. Veja o console para detalhes.");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div>
      <button className="new-task" onClick={() => setShowModal(true)} title="Nova tarefa"></button>
      {showModal && (
        <div className="modal-overlay" onClick={() => setShowModal(false)}>
          <div className="modal-content" onClick={(e) => e.stopPropagation()}>
            <h3>Criar nova tarefa</h3>
            <form onSubmit={handleCreate} className="modal-form">
              <input
                type="text"
                placeholder="Título da tarefa"
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                disabled={loading}
                required
              />
              <textarea
                placeholder="Descrição (opcional)"
                value={description}
                onChange={(e) => setDescription(e.target.value)}
                disabled={loading}
              />
              <div className="modal-actions">
                <button type="submit" disabled={loading}>
                  {loading ? "Criando..." : "Criar"}
                </button>
                <button type="button" onClick={() => setShowModal(false)} className="cancel-btn">Cancelar
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}

export default CardForm;
