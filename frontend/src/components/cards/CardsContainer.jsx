import { useEffect, useState } from "react";
import CardItem from "./CardItem";
import CardForm from "./CardForm";
import "./CardStyle.css";
import { useDroppable } from "@dnd-kit/core";
import { SortableContext, verticalListSortingStrategy } from "@dnd-kit/sortable";
import SortableCard from "./SortableCard";

function CardsContainer({ listId, cards = [], onCardsUpdated }) {
  const [localCards, setLocalCards] = useState(cards);

  // 🔹 Permitir drop mesmo quando não há cards
  const { setNodeRef, isOver } = useDroppable({
    id: String(listId),
    data: { listId },
  });

  useEffect(() => {
    setLocalCards(cards);
  }, [cards]);

  return (
    <div
      ref={setNodeRef}
      className={`cards-container ${isOver ? "over" : ""}`}
      id={String(listId)}
    >
      <SortableContext
        id={String(listId)}
        items={localCards.map((c) => String(c.id))}
        strategy={verticalListSortingStrategy}
      >
        {Array.isArray(localCards) && localCards.length > 0 ? (
          localCards.map((card) => (
            <SortableCard
              key={card.id}
              id={String(card.id)}
              data={{ listId }}
            >
              <CardItem card={card} onUpdated={onCardsUpdated} />
            </SortableCard>
          ))
        ) : (
          <div className="empty-drop-zone">
            Solte aqui
          </div>
        )}
      </SortableContext>

      <CardForm listId={listId} onCardCreated={onCardsUpdated} />
    </div>
  );
}

export default CardsContainer;
