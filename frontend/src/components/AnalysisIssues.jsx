const labels = {
  unsupported: 'Unsupported format',
  unverified_jpeg: 'JPEG with unknown manufacturer',
  unsupported_jpeg: 'JPEG from an unsupported manufacturer',
  camera_make_mismatch: 'RAW camera manufacturer does not match format',
  unreadable_image: 'Unreadable image',
  inaccessible_folder: 'Inaccessible folder',
};

/** Explains omitted files and folders without concealing partial results. */
export default function AnalysisIssues({ issues }) {
  if (!issues.length) return null;
  const counts = Object.fromEntries(Object.keys(labels).map((kind) => [kind, 0]));
  for (const issue of issues) {
    counts[issue.kind] = (counts[issue.kind] ?? 0) + 1;
  }

  return (
    <section className="issues" aria-labelledby="issues-title">
      <h2 id="issues-title">Results may be incomplete</h2>
      <p>Some images or folders were skipped or could not be inspected.</p>
      <ul className="issue-counts">
        {Object.entries(labels).map(([kind, label]) => <li key={kind}>{label}: <strong>{counts[kind]}</strong></li>)}
      </ul>
      <details>
        <summary>Show affected items ({issues.length})</summary>
        <ul className="issue-list">
          {issues.map((issue, index) => (
            <li key={`${issue.kind}-${issue.path}-${index}`}>
              <strong>{labels[issue.kind] ?? issue.kind}</strong>: {issue.path}<br />
              <span>{issue.message}</span>
            </li>
          ))}
        </ul>
      </details>
    </section>
  );
}
