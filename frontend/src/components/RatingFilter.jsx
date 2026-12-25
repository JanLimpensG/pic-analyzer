/** Selects an exact embedded star rating, all images, or unrated images. */
export default function RatingFilter({ rating, onChange, disabled }) {
  const stars = rating.mode === 'rated' ? rating.stars : 0;
  return (
    <section className="rating-filter" aria-label="Filter by photo rating">
      <div>
        <h2>Photo rating</h2>
        <p className="muted">Match exactly; select an active star again for No rating.</p>
      </div>
      <div className="rating-controls" role="group" aria-label="Photo rating">
        <button type="button" className="rating-mode" aria-pressed={rating.mode === 'any'}
          disabled={disabled} onClick={() => onChange({ mode: 'any' })}>Any</button>
        <button type="button" className="rating-mode" aria-pressed={rating.mode === 'unrated'}
          disabled={disabled} onClick={() => onChange({ mode: 'unrated' })}>No rating</button>
        <span className="stars" role="group" aria-label="Exact star rating">
          {[1, 2, 3, 4, 5].map((value) => (
            <button key={value} type="button" className="star" aria-label={`${value} ${value === 1 ? 'star' : 'stars'}`}
              aria-pressed={rating.mode === 'rated' && rating.stars === value} disabled={disabled}
              onClick={() => onChange(stars === value ? { mode: 'unrated' } : { mode: 'rated', stars: value })}>
              <span aria-hidden="true">{value <= stars ? '★' : '☆'}</span>
            </button>
          ))}
        </span>
      </div>
      <p className="muted rating-note">Nikon camera and Windows/EXIF rating tags are ignored for now; embedded XMP ratings are used.</p>
    </section>
  );
}
