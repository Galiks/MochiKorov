import CardFace from './CardFace'

export default function CardDetailModal({ card, count, onBuy, onClose, readOnly }) {
  return (
    <div className="modal-overlay" onClick={(e) => e.target === e.currentTarget && onClose()}>
      <div className="modal-box card-detail-modal">
        <CardFace card={card} count={count} showDescription />

        <div className="cc-actions">
          {!readOnly && (
            <button className="btn-primary" onClick={onBuy}>Купить</button>
          )}
          <button className="btn-secondary" onClick={onClose}>{readOnly ? 'Закрыть' : 'Отмена'}</button>
        </div>
      </div>
    </div>
  )
}