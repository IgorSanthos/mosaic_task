import { useState } from "react";
import "./CommentStyle.css";

function CommentForm({ cardId, onCommentCreated }) {
  const [showModal, setShowModal] = useState(false);
  const [body, setBody] = useState("");
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (e) => {
    e.preventDefault();
    if (!body.trim()) return;

    try {
      setLoading(true);
      const res = await fetch("http://localhost:8080/api/comments", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ card_id: cardId, body }),
      });

      if (!res.ok) throw new Error(`Erro ao criar comentário (${res.status})`);

      setBody("");
      setShowModal(false);
      if (onCommentCreated) onCommentCreated();
    } catch (err) {
      console.error("Erro ao criar comentário:", err);
      alert("Erro ao adicionar comentário.");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div>
      {/* 🔹 Botão para abrir o popup */}
      <button
        className="plus-btn"
        onClick={() => setShowModal(true)}
        title="Novo comentário"
      >
      </button>

      {/* 🔹 Modal */}
      {showModal && (
        <div className="modal-overlay" onClick={() => setShowModal(false)}>
          <div
            className="modal-content"
            onClick={(e) => e.stopPropagation()} // evita fechar clicando dentro
          >
            <h3>Novo comentário</h3>
            <form onSubmit={handleSubmit} className="modal-form">
              <textarea
                placeholder="Escreva seu comentário..."
                value={body}
                onChange={(e) => setBody(e.target.value)}
                disabled={loading}
                required
              />
              <div className="modal-actions">
                <button type="plus-btn" disabled={loading || !body.trim()}>
                  {loading ? "Enviando..." : "Enviar"}
                </button>
                <button
                  type="button"
                  onClick={() => setShowModal(false)}
                >
                  Cancelar
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}

export default CommentForm;
