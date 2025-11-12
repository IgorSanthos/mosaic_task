import { useSortable } from "@dnd-kit/sortable";
import { CSS } from "@dnd-kit/utilities";

function SortableCard({ id, children, data }) {
  const {
    attributes,
    listeners,
    setNodeRef,
    transform,
    transition,
    isDragging,
  } = useSortable({ id, data });

  const style = {
    transform: CSS.Transform.toString(transform),
    transition,
    background: "#fff",
    borderRadius: "6px",
    boxShadow: isDragging ? "0 4px 12px rgba(0,0,0,0.15)" : "0 1px 2px rgba(0,0,0,0.1)",
    marginBottom: "0.5rem",
  };

  return (
    <div ref={setNodeRef} style={style} className="sortable-card">
      {/* 🔹 Drag handle — só isso inicia o drag */}
      <div
        className="drag-handle"
        {...attributes}
        {...listeners}
      >
        ⠿
      </div>
      <div className="card-body">{children}</div>
    </div>
  );
}

export default SortableCard;
