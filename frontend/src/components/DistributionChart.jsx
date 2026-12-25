import { useState } from 'react';
import { Cell, Pie, PieChart, ResponsiveContainer } from 'recharts';

const colors = ['#397f78', '#cf8c53', '#617fa5', '#b95e6a', '#8a79a8', '#9d9c4a', '#4d9dab', '#b17f93'];

/** Displays an interactive distribution and an accessible count and percentage table. */
export default function DistributionChart({ title, distribution, selectedId, onSelect, disabled }) {
  const { categories, denominator, unknownCount, unknownId } = distribution;
  const [hovered, setHovered] = useState(null);
  const [sort, setSort] = useState({ column: 'percentage', direction: 'descending' });
  const unknownPercentage = denominator ? unknownCount * 100 / denominator : 0;
  const slices = categories.filter((category) => category.count > 0);
  if (unknownCount > 0) {
    slices.push({ id: unknownId, label: 'Unknown', count: unknownCount, percentage: unknownPercentage });
  }
  const active = selectedId ?? hovered;
  const activeSlice = slices.find((slice) => slice.id === active);
  const rows = [...slices].sort((a, b) => {
    const comparison = sort.column === 'label'
      ? a.label.localeCompare(b.label)
      : a[sort.column] - b[sort.column];
    return (sort.direction === 'ascending' ? comparison : -comparison) ||
      a.label.localeCompare(b.label);
  });

  /** Changes this chart's table order without altering its pie or selection. */
  function sortBy(column) {
    setSort((current) => ({
      column,
      direction: current.column === column
        ? (current.direction === 'ascending' ? 'descending' : 'ascending')
        : (column === 'label' ? 'ascending' : 'descending'),
    }));
  }

  if (denominator === 0) {
    return (
      <section className="chart-card" aria-label={`${title} statistics`}>
        <h2>{title}</h2><p className="muted">No matching photos for this statistic.</p>
      </section>
    );
  }

  return (
    <section className="chart-card" aria-label={`${title} statistics`}>
      <h2>{title}</h2>
      {(distribution.kind === 'focalLength' || distribution.kind === 'shutterSpeed') && (
        <p className="muted range-note">Range labels are rounded; grouping uses exact boundaries.</p>
      )}
      {slices.length > 0 && (
        <div className="pie-layout">
          <div className="pie-visual" aria-hidden="true" aria-disabled={disabled}>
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
                  onClick={(_, index) => { if (!disabled) onSelect(distribution.kind, slices[index].id); }}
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
                  aria-pressed={selectedId === slice.id}
                  disabled={disabled}
                  onFocus={() => setHovered(slice.id)}
                  onBlur={() => setHovered(null)}
                  onClick={() => onSelect(distribution.kind, slice.id)}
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
        <thead>
          <tr>
            {[['label', 'Value'], ['count', 'Images'], ['percentage', 'Share']].map(([column, label]) => (
              <th key={column} scope="col" aria-sort={sort.column === column ? sort.direction : undefined}>
                <button type="button" className="table-sort" onClick={() => sortBy(column)}>
                  {label}
                  {sort.column === column && <span aria-hidden="true">{sort.direction === 'ascending' ? ' ▲' : ' ▼'}</span>}
                </button>
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((row) => (
            <tr key={row.id}>
              <td>{row.label}</td><td>{row.count}</td><td>{row.percentage.toFixed(1)}%</td>
            </tr>
          ))}
        </tbody>
      </table>
    </section>
  );
}
