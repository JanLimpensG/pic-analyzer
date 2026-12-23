import { useState } from 'react';
import { Cell, Pie, PieChart, ResponsiveContainer } from 'recharts';

const colors = ['#397f78', '#cf8c53', '#617fa5', '#b95e6a', '#8a79a8', '#9d9c4a', '#4d9dab', '#b17f93'];

/** Displays an interactive distribution and an accessible count and percentage table. */
export default function DistributionChart({ title, distribution }) {
  const { categories, denominator, unknownCount } = distribution;
  const [pinned, setPinned] = useState(null);
  const [hovered, setHovered] = useState(null);
  const unknownPercentage = denominator ? unknownCount * 100 / denominator : 0;
  const slices = categories.filter((category) => category.count > 0).map((category) => ({
    ...category,
    id: `known:${category.label}`,
  }));
  if (unknownCount > 0) {
    slices.push({ id: 'unknown', label: 'Unknown', count: unknownCount, percentage: unknownPercentage });
  }
  const active = pinned ?? hovered;
  const activeSlice = slices.find((slice) => slice.id === active);

  /** Toggles a persistent selection without changing the underlying distribution. */
  function toggle(id) {
    setPinned((current) => current === id ? null : id);
  }

  return (
    <section className="chart-card" aria-label={`${title} statistics`}>
      <h2>{title}</h2>
      {(distribution.kind === 'focalLength' || distribution.kind === 'shutterSpeed') && (
        <p className="muted range-note">Range labels are rounded; grouping uses exact boundaries.</p>
      )}
      {slices.length > 0 && (
        <div className="pie-layout">
          <div className="pie-visual" aria-hidden="true">
            <ResponsiveContainer width="100%" height={240}>
              <PieChart>
                <Pie
                  data={slices}
                  dataKey="count"
                  nameKey="label"
                  outerRadius="90%"
                  isAnimationActive={false}
                  onMouseEnter={(_, index) => setHovered(slices[index].id)}
                  onMouseLeave={() => setHovered(null)}
                  onClick={(_, index) => toggle(slices[index].id)}
                >
                  {slices.map((slice, index) => (
                    <Cell
                      key={slice.id}
                      fill={colors[index % colors.length]}
                      opacity={active && active !== slice.id ? 0.4 : 1}
                      stroke={active === slice.id ? '#1b3430' : '#fff'}
                      strokeWidth={active === slice.id ? 3 : 1}
                    />
                  ))}
                </Pie>
              </PieChart>
            </ResponsiveContainer>
          </div>
          <ul className="pie-legend" aria-label={`${title} categories`}>
            {slices.map((slice, index) => (
              <li key={slice.id}>
                <button
                  type="button"
                  className="legend-button"
                  aria-label={`${slice.label}: ${slice.count} images (${slice.percentage.toFixed(1)}%)`}
                  aria-pressed={pinned === slice.id}
                  onFocus={() => setHovered(slice.id)}
                  onBlur={() => setHovered(null)}
                  onClick={() => toggle(slice.id)}
                >
                  <span className="legend-swatch" style={{ backgroundColor: colors[index % colors.length] }} aria-hidden="true" />
                  <span className="legend-label">{slice.label}</span>
                </button>
              </li>
            ))}
          </ul>
        </div>
      )}
      {activeSlice && (
        <p className="chart-detail" role="status">
          {activeSlice.label}: {activeSlice.count} images ({activeSlice.percentage.toFixed(1)}%)
        </p>
      )}
      {categories.length === 0 && <p className="muted">No known values for this statistic.</p>}
      <table>
        <thead><tr><th>Value</th><th>Images</th><th>Share</th></tr></thead>
        <tbody>
          {categories.map((category) => (
            <tr key={category.label}>
              <td>{category.label}</td><td>{category.count}</td><td>{category.percentage.toFixed(1)}%</td>
            </tr>
          ))}
          {unknownCount > 0 && (
            <tr><td>Unknown</td><td>{unknownCount}</td><td>{unknownPercentage.toFixed(1)}%</td></tr>
          )}
        </tbody>
      </table>
    </section>
  );
}
