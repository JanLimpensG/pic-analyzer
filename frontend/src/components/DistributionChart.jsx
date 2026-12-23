import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';

/** Displays a distribution with an accessible count and percentage table. */
export default function DistributionChart({ title, distribution, metadata = true }) {
  const { categories, denominator, unknownCount } = distribution;
  const unknownPercentage = denominator ? (unknownCount * 100 / denominator).toFixed(1) : '0.0';

  return (
    <section className="chart-card" aria-label={`${title} statistics`}>
      <h2>{title}</h2>
      {categories.length ? (
        <div className="chart-scroll" aria-hidden="true">
          <div style={{ height: Math.max(180, categories.length * 38 + 40) }}>
            <ResponsiveContainer width="100%" height="100%">
              <BarChart data={categories} layout="vertical" margin={{ left: 10, right: 24 }}>
                <CartesianGrid strokeDasharray="3 3" horizontal={false} />
                <XAxis type="number" allowDecimals={false} />
                <YAxis type="category" dataKey="label" width={130} />
                <Tooltip />
                <Bar dataKey="count" fill="#397f78" radius={[0, 4, 4, 0]} />
              </BarChart>
            </ResponsiveContainer>
          </div>
        </div>
      ) : <p className="muted">No known values for this statistic.</p>}
      <table>
        <thead><tr><th>Value</th><th>Images</th><th>Share</th></tr></thead>
        <tbody>
          {categories.map((category) => (
            <tr key={category.label}>
              <td>{category.label}</td><td>{category.count}</td><td>{category.percentage.toFixed(1)}%</td>
            </tr>
          ))}
          {metadata && <tr><td>Unknown</td><td>{unknownCount}</td><td>{unknownPercentage}%</td></tr>}
        </tbody>
      </table>
    </section>
  );
}
