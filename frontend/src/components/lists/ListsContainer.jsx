import ListItem from "./ListItem";
import "./ListStyle.css";

function ListsContainer({ lists, onUpdated }) {
  return (
    <div className="lists-container">
      {Array.isArray(lists) &&
        lists.map((list) => (
          <div key={list.id} className="list-column">
            <ListItem list={list} onUpdated={onUpdated} />
          </div>
        ))}
    </div>
  );
}

export default ListsContainer;
