import { useEffect, useState } from "react";
import { useParams, Link } from "react-router-dom";
import ListForm from "../components/lists/ListForm";
import ListItem from "../components/lists/ListItem";
import "./BoardPage.css";
import { DndContext, closestCorners, DragOverlay } from "@dnd-kit/core";

function BoardPage() {
  const { id } = useParams();
  const [boardTitle, setBoardTitle] = useState("");
  const [lists, setLists] = useState([]);
  const [cardsByList, setCardsByList] = useState({});
  const [draggedCard, setDraggedCard] = useState(null); // agora recebe o card inteiro
  const [isListModalOpen, setIsListModalOpen] = useState(false);

  // 🔹 Carregar listas
  const fetchLists = async () => {
    try {
      const res = await fetch(`http://localhost:8080/api/lists?board_id=${id}`);
      const data = await res.json();
      const listsArr = Array.isArray(data) ? data : [];
      listsArr.sort((a, b) => (a.position ?? a.id) - (b.position ?? b.id));
      setLists(listsArr);
    } catch (err) {
      console.error("Erro ao carregar listas:", err);
    }
  };

  // 🔹 Título do board
  const fetchBoardTitle = async () => {
    try {
      const res = await fetch(`http://localhost:8080/api/boards/${id}`);
      const data = await res.json();
      setBoardTitle(data.title || "");
    } catch (err) {
      console.error("Erro ao carregar título do board:", err);
    }
  };

  // 🔹 Buscar cards de uma lista
  const fetchCardsForList = async (listId) => {
    try {
      const res = await fetch(`http://localhost:8080/api/cards/list/${listId}`);
      const data = await res.json();
      return Array.isArray(data) ? data : [];
    } catch {
      return [];
    }
  };

  // 🔹 Atualizar todas listas + cards
  const refreshAllCards = async () => {
    const updated = {};
    for (const list of lists) {
      updated[list.id] = await fetchCardsForList(list.id);
    }
    setCardsByList(updated);
  };

  useEffect(() => {
    fetchLists();
    fetchBoardTitle();
  }, [id]);

  useEffect(() => {
    if (lists.length > 0) refreshAllCards();
  }, [lists]);

  // 🔹 Quando o card muda de lista
  const handleCardMoved = async (cardId, newListId) => {
    try {
      await fetch(`http://localhost:8080/api/cards/${cardId}`, {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ list_id: newListId }),
      });

      await refreshAllCards();
    } catch (err) {
      console.error("Erro ao mover card:", err);
    }
  };

  return (
    <div className="board-page">
      <div className="board-header">
        <Link to="/" className="back-link">
          <img src="/src/assets/img/back.png" alt="" />
        </Link>
        <h1 className="board-title">{boardTitle || `Board #${id}`}</h1>
        <div className="new-list-section"
          onClick={() => setIsListModalOpen(true)}>
          <button className="add-list-btn"></button>
          Nova Lista
        </div>
      </div>


      <ListForm
        isOpen={isListModalOpen}
        onClose={() => setIsListModalOpen(false)}
        onListCreated={fetchLists}
        boardId={id}
      />
      {/* 🔹 CONTEXTO DnD */}
      <DndContext
        collisionDetection={closestCorners}
        onDragStart={(event) => {
          const activeId = event.active.id;

          // encontra card pelo ID
          let found = null;
          for (const listId in cardsByList) {
            const arr = cardsByList[listId] || [];
            const f = arr.find((c) => String(c.id) === String(activeId));
            if (f) {
              found = f;
              break;
            }
          }
          setDraggedCard(found);
        }}
        onDragEnd={(event) => {
          const { active, over } = event;
          if (!over) {
            setDraggedCard(null);
            return;
          }

          const activeCardId = Number(active.id);
          let newListId = null;

          if (over.data?.current?.listId) {
            newListId = over.data.current.listId;
          } else if (!isNaN(Number(over.id))) {
            newListId = Number(over.id);
          }

          if (activeCardId && newListId) {
            handleCardMoved(activeCardId, newListId);
          }

          setDraggedCard(null);
        }}
      >
        <div className="lists-container">
          {lists.length === 0 ? (
            <p className="empty-state-message">Nenhuma lista criada ainda.</p>
          ) : (
            lists.map((list) => (
              <ListItem
                key={list.id}
                list={list}
                cards={cardsByList[list.id] || []}
                onUpdated={fetchLists}
                onCardsUpdated={refreshAllCards}
              />
            ))
          )}
        </div>

        {/* 🔥 DRAG OVERLAY — sombra flutuante do card */}
        <DragOverlay>
          {draggedCard ? (
            <div className="drag-overlay">
              <div className="drag-overlay-inner">
                <strong>{draggedCard.title}</strong>
                {draggedCard.description && (
                  <p>{draggedCard.description}</p>
                )}
              </div>
            </div>
          ) : null}
        </DragOverlay>
      </DndContext>
    </div>
  );
}

export default BoardPage;
