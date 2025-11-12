import { useState } from "react";
import CardsContainer from "../cards/CardsContainer";
import "./ListStyle.css";

function ListItem({ list, cards = [], onUpdated, onCardsUpdated }) {
  const [editing, setEditing] = useState(false);
  const [title, setTitle] = useState(list.title);

  const handleDelete = async () => {
    if (!window.confirm("Tem certeza que deseja excluir esta lista?")) return;
    try {
      await fetch(`http://localhost:8080/api/lists/${list.id}`, {
        method: "DELETE",
      });
      if (onUpdated) onUpdated(); // recarrega as listas do board
    } catch (err) {
      console.error("Erro ao excluir lista:", err);
    }
  };

  const handleUpdate = async () => {
    if (!title.trim()) return;
    try {
      await fetch(`http://localhost:8080/api/lists/${list.id}`, {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ title }),
      });
      setEditing(false);
      if (onUpdated) onUpdated();
    } catch (err) {
      console.error("Erro ao atualizar lista:", err);
    }
  };

  return (
    <div className="list-item">
      <div className="list-header">
        {editing ? (
          <input
            type="text"
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            onBlur={handleUpdate}
            onKeyDown={(e) => e.key === "Enter" && handleUpdate()}
            autoFocus
          />
        ) : (
          <h2 onClick={() => setEditing(true)}>{list.title}</h2>
        )}
        <button className="delete-btn" onClick={handleDelete}></button>
      </div>

      {/* 🔹 Renderiza os cards da lista */}
      <CardsContainer
        listId={list.id}
        cards={cards}
        onCardsUpdated={onCardsUpdated}
      />
    </div>
  );
}

export default ListItem;
