import { useRef, useState } from 'react';
import { AnalyzeFolder, ApplyFilter, SelectFolder } from '../wailsjs/go/main/App';
import { EventsOn } from '../wailsjs/runtime/runtime';
import AnalysisIssues from './components/AnalysisIssues';
import DistributionChart from './components/DistributionChart';
import ShootingCharts from './components/ShootingCharts';
import './App.css';

const equipmentTitles = {
  aperture: 'Aperture',
  focalLength: 'Focal length',
  lens: 'Lens',
  camera: 'Camera',
  cameraBrand: 'Camera brand',
};
const chartTitles = { ...equipmentTitles, iso: 'ISO', shutterSpeed: 'Shutter speed', captureMonth: 'Capture month', format: 'File format' };

/** Provides the local folder-selection and photo-statistics dashboard. */
export default function App() {
  const [result, setResult] = useState(null);
  const [collectionVersion, setCollectionVersion] = useState(0);
  const [busy, setBusy] = useState(false);
  const [activeFolder, setActiveFolder] = useState('');
  const [progress, setProgress] = useState(null);
  const [error, setError] = useState('');
  const [filter, setFilter] = useState(null);
  const [filterBusy, setFilterBusy] = useState(false);
  const inFlight = useRef(false);

  /** Selects one folder and replaces the previous results only after success. */
  async function chooseFolder() {
    if (inFlight.current) return;
    inFlight.current = true;
    setBusy(true);
    setError('');
    let stopProgress;
    try {
      const folder = await SelectFolder();
      if (!folder) return;
      setActiveFolder(folder);
      setProgress(null);
      stopProgress = EventsOn('analysis:progress', setProgress);
      const next = await AnalyzeFolder(folder);
      setResult(next);
      setFilter(null);
      setCollectionVersion((version) => version + 1);
    } catch (failure) {
      setError(String(failure));
    } finally {
      if (stopProgress) stopProgress();
      setProgress(null);
      setActiveFolder('');
      setBusy(false);
      inFlight.current = false;
    }
  }

  /** Applies a category to the complete collection, or clears the active category. */
  async function selectCategory(kind, categoryId) {
    if (inFlight.current) return;
    setError('');
    if (filter?.chartKind === kind && filter.categoryId === categoryId) {
      setFilter(null);
      return;
    }
    inFlight.current = true;
    setFilterBusy(true);
    try {
      const next = await ApplyFilter(result.revision, kind, categoryId);
      if (next.revision !== result.revision || next.chartKind !== kind || next.categoryId !== categoryId) {
        throw new Error('The filter response does not match the current collection.');
      }
      setFilter(next);
    } catch (failure) {
      setError(String(failure));
    } finally {
      setFilterBusy(false);
      inFlight.current = false;
    }
  }

  const disabled = busy || filterBusy;
  const distributions = filter?.distributions ?? result?.distributions;
  const source = filter && result.distributions.find((item) => item.kind === filter.chartKind);
  const filterLabel = source && (source.unknownId === filter.categoryId
    ? 'Unknown'
    : source.categories.find((category) => category.id === filter.categoryId)?.label);

  return (
    <main className="app-shell">
      <header className="header">
        <div>
          <p className="eyebrow">YOUR PHOTOGRAPHY, IN PERSPECTIVE</p>
          <h1>Pic Analyzer</h1>
          <p className="muted">Discover the patterns behind your photos.</p>
        </div>
        <button type="button" onClick={chooseFolder} disabled={disabled}>
          {busy ? 'Working…' : 'Choose folder'}
        </button>
      </header>

      <section className="collection-bar" aria-label="Collection details">
        <div>
          <strong>{result ? result.selectedFolder : 'No folder selected'}</strong>
          <p>{result ? `${result.inspectedCount} images inspected` : 'Choose a folder to start.'}</p>
        </div>
        <span>Fujifilm, Sony, Nikon, Panasonic and Olympus · Folder links are not followed</span>
      </section>

      {busy && (
        <div className="notice" role="status">
          {!activeFolder ? 'Opening folder picker…' : !progress ? 'Finding images…' : progress.total === 0 ? 'No supported files found. Finishing analysis…' : (
            <>
              <p>Checking image metadata: {progress.completed} of {progress.total} files</p>
              <progress aria-label="Image metadata progress" value={progress.completed} max={progress.total} />
            </>
          )}
        </div>
      )}
      {error && <p className="error" role="alert">{error}</p>}
      {filter && (
        <div className="notice filter-status">
          <p role="status">Filtered by {chartTitles[filter.chartKind]}: {filterLabel} · {filter.matchingCount} of {filter.totalCount} images</p>
          <button type="button" disabled={disabled} onClick={() => { setError(''); setFilter(null); }}>Clear filter</button>
        </div>
      )}
      {!result && !busy && <section className="empty"><h2>See how you shoot</h2><p>Select a folder to explore your camera, lens, aperture, and focal length.</p></section>}
      {result && result.inspectedCount === 0 && <section className="empty"><h2>No inspectable images</h2><p>No supported photos were found in this folder.</p></section>}
      {result && <AnalysisIssues issues={result.issues} />}
      {result && result.inspectedCount > 0 && (
        <div className="chart-grid" key={collectionVersion}>
          {distributions.filter((item) => equipmentTitles[item.kind]).map((item) => (
            <DistributionChart key={item.kind} title={equipmentTitles[item.kind]} distribution={item}
              selectedId={filter?.chartKind === item.kind ? filter.categoryId : null}
              onSelect={selectCategory} disabled={disabled} />
          ))}
          <ShootingCharts distributions={distributions} filter={filter} onSelect={selectCategory} disabled={disabled} />
        </div>
      )}
    </main>
  );
}
