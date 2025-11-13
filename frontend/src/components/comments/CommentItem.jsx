import { useState } from "react";
import { toast } from "react-toastify";

function CommentItem({ comment, onUpdated }) {
  const [editing, setEditing] = useState(false);
  const [body, setBody] = useState(comment.body);
  const [loading, setLoading] = useState(false);

  // 🔹 Atualizar comentário
  const handleSave = async () => {
    if (!body.trim()) return;
    try {
      setLoading(true);
      const res = await fetch(`http://localhost:8080/api/comments/${comment.id}`, {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ body }),
      });

      if (!res.ok) throw new Error(`Erro ao salvar comentário (${res.status})`);
      setEditing(false);
      if (onUpdated) onUpdated();
    } catch (err) {
      console.error("Erro ao atualizar comentário:", err);
      toast.error("Erro ao salvar comentário.");
    } finally {
      setLoading(false);
    }
  };

  // 🔹 Deletar comentário
  const handleDelete = async () => {
    if (!window.confirm("Excluir este comentário?")) return;
    try {
      const res = await fetch(`http://localhost:8080/api/comments/${comment.id}`, {
        method: "DELETE",
      });

      if (!res.ok) throw new Error(`Erro ao deletar comentário (${res.status})`);
      if (onUpdated) onUpdated();
    } catch (err) {
      console.error("Erro ao deletar comentário:", err);
      toast.error("Erro ao excluir comentário.");
    }
  };

  return (
    <div className="comment-item">
      {editing ? (
        <input
          value={body}
          onChange={(e) => setBody(e.target.value)}
          onBlur={handleSave}
          disabled={loading}
          autoFocus
        />
      ) : (
        <p onClick={() => setEditing(true)}>{body}</p>
      )}

      <button className="delete-btn" onClick={handleDelete} title="Excluir comentário"></button>
    </div>
  );
}

export default CommentItem;
