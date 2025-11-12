import { useState } from "react";
import "./ListStyle.css";

function ListForm({ boardId, onListCreated }) {
  const [title, setTitle] = useState("");

  const handleSubmit = (e) => {
    e.preventDefault();
    if (!title.trim()) return;

    fetch("http://localhost:8080/api/lists", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ board_id: Number(boardId), title }),
    })
      .then((res) => res.json())
      .then(() => {
        setTitle("");
        onListCreated();
      })
      .catch((err) => console.error("Erro ao criar lista:", err));
  };

  return (
    <form onSubmit={handleSubmit} className="list-form">
      <input
        type="text"
        placeholder="Nova lista..."
        value={title}
        onChange={(e) => setTitle(e.target.value)}
      />
      <button type="plus-btn"></button>
    </form>
  );
}

export default ListForm;
