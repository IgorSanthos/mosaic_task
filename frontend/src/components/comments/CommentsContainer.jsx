import { useEffect, useState } from "react";
import CommentItem from "./CommentItem";
import CommentForm from "./CommentForm";
import "./CommentStyle.css";

function CommentsContainer({ cardId }) {
  const [comments, setComments] = useState([]); // ✅ array inicial
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(null);

  // 🔹 Buscar comentários do card
  const fetchComments = async () => {
    if (!cardId) return;
    try {
      setLoading(true);
      setError(null);

      const res = await fetch(`http://localhost:8080/api/comments/card/${cardId}`);
      if (!res.ok) throw new Error(`Erro ao carregar comentários (${res.status})`);

      const data = await res.json();
      const arr = Array.isArray(data) ? data : [];
      arr.sort((a, b) => (a.id ?? 0) - (b.id ?? 0));
      setComments(arr);
    } catch (err) {
      console.error("Erro ao carregar comentários:", err);
      setError("Erro ao carregar comentários.");
    } finally {
      setLoading(false);
    }
  };

  const handleUpdated = () => {
    fetchComments();
  };

  useEffect(() => {
    fetchComments();
  }, [cardId]);

  return (
    <div className="comments-container">
      <h4>💬 Comentários</h4>

      {loading && <p>Carregando...</p>}
      {error && <p>{error}</p>}

      {Array.isArray(comments) && comments.length > 0 ? (
        comments.map((comment) => (
          <CommentItem key={comment.id} comment={comment} onUpdated={handleUpdated} />
        ))
      ) : (
        !loading && <p>Nenhum comentário ainda.</p>
      )}

      <CommentForm cardId={cardId} onCommentCreated={handleUpdated} />
    </div>
  );
}

export default CommentsContainer;
