import { useState } from "react";
import CommentsContainer from "../comments/CommentsContainer";
import { toast } from "react-toastify";
import "./CardStyle.css";

function CardItem({ card, onUpdated }) {
  const [editing, setEditing] = useState(false);
  const [title, setTitle] = useState(card.title);
  const [description, setDescription] = useState(card.description || "");

  const save = async (e) => {
    e.stopPropagation(); // evita interferência com drag
    try {
      const res = await fetch(`http://localhost:8080/api/cards/${card.id}`, {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ title, description }),
      });

      if (!res.ok) {
        const text = await res.text();
        console.error("Erro ao salvar card:", text);
        toast.error("Erro ao salvar card.");
        return;
      }

      setEditing(false);
      if (onUpdated) onUpdated();
    } catch (err) {
      console.error("Erro ao atualizar card:", err);
      toast.error("Falha ao atualizar card.");
    }
  };

  const deleteCard = async (e) => {
    e.stopPropagation(); // impede que o clique inicie drag
    if (!window.confirm("Excluir este card?")) return;

    try {
      const res = await fetch(`http://localhost:8080/api/cards/${card.id}`, {
        method: "DELETE",
      });

      if (!res.ok) {
        const text = await res.text();
        console.error("Erro ao deletar card:", text);
        toast.error("Erro ao deletar card.");
        return;
      }

      if (onUpdated) onUpdated();
    } catch (err) {
      console.error("Erro ao deletar card:", err);
      toast.error("Falha ao deletar card.");
    }
  };

  return (
    <div className="card-item">
      {editing ? (
        <>
          <input
            value={title}
            onChange={(e) => setTitle(e.target.value)}
          />
          <textarea
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            rows={2}
          />
          <div className="card-btn">
            <button
            className="card-icon-btn save-card-btn"
              onPointerDown={(e) => e.stopPropagation()}
              onClick={save}
            >
            </button>
            <button className="card-icon-btn cancel-card-btn"
              onPointerDown={(e) => e.stopPropagation()}
              onClick={() => setEditing(false)}
            >
            </button>
          </div>
        </>
      ) : (
        <>
          <strong>{card.title}</strong>
          {card.description && (
            <p>
              {card.description}
            </p>
          )}
          <div className="card-btn">
            <button
              className="card-icon-btn edit-card-btn"
              onPointerDown={(e) => e.stopPropagation()}
              onClick={() => setEditing(true)}
            >
            </button>
            <button
              className="card-icon-btn delete-card-btn"
              onPointerDown={(e) => e.stopPropagation()}
              onClick={deleteCard}
            >
            </button>
          </div>

          {/* Comentários */}
          <div>
            <CommentsContainer cardId={card.id} />
          </div>
        </>
      )}
    </div>
  );
}

export default CardItem;
