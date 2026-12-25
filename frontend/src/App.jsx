import { useEffect, useRef, useState } from 'react';
import { AnalyzeFolder, ApplyRatingFilter, SelectFolder } from '../wailsjs/go/main/App';
import { EventsOn } from '../wailsjs/runtime/runtime';
import AnalysisIssues from './components/AnalysisIssues';
import DistributionChart from './components/DistributionChart';
import ShootingCharts from './components/ShootingCharts';
import RatingFilter from './components/RatingFilter';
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
  const [view, setView] = useState(null);
  const [filterBusy, setFilterBusy] = useState(false);
  const inFlight = useRef(false);
  const filterFocus = useRef(null);

  // Disabling a pending control can move keyboard focus to the document body.
  useEffect(() => {
    if (!filterBusy && filterFocus.current) {
      const target = filterFocus.current;
      filterFocus.current = null;
      if (target.isConnected && document.activeElement === document.body) target.focus();
    }
  }, [filterBusy]);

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
      if (!next.view || next.view.revision !== next.revision) {
        throw new Error('The initial view does not match the analyzed collection.');
      }
      setResult(next);
      setView(next.view);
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

  /** Commits rating, chart, and distributions together only after a successful response. */
  async function updateFilters(rating, chart) {
    if (inFlight.current) return;
    setError('');
    filterFocus.current = document.activeElement;
    inFlight.current = true;
    setFilterBusy(true);
    try {
      const next = await ApplyRatingFilter(result.revision, rating, chart);
      if (next.revision !== result.revision || next.rating.mode !== rating.mode ||
          next.rating.stars !== rating.stars ||
          (next.chart?.kind ?? null) !== (chart?.kind ?? null) ||
          (next.chart?.categoryId ?? null) !== (chart?.categoryId ?? null)) {
        throw new Error('The filter response does not match the current collection.');
      }
      setView(next);
    } catch (failure) {
      setError(String(failure));
    } finally {
      setFilterBusy(false);
      inFlight.current = false;
    }
  }

  /** Selects or clears one chart category while preserving the rating criterion. */
  function selectCategory(kind, categoryId) {
    const chart = view.chart?.kind === kind && view.chart.categoryId === categoryId
      ? null : { kind, categoryId };
    updateFilters(view.rating, chart);
  }

  const disabled = busy || filterBusy;
  const distributions = view?.distributions;
  const chart = view?.chart;
  const ratingLabel = view?.rating.mode === 'rated'
    ? `${view.rating.stars} ${view.rating.stars === 1 ? 'star' : 'stars'}`
    : view?.rating.mode === 'any' ? 'Any' : 'No rating';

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
      {view && (
        <RatingFilter rating={view.rating} disabled={disabled}
          onChange={(rating) => updateFilters(rating, view.chart)} />
      )}
      {view && (
        <div className="notice filter-status">
          <p role="status">Rating: {ratingLabel}{chart && ` · ${chartTitles[chart.kind]}: ${chart.label}`} · {view.matchingCount} of {view.totalCount} images</p>
          {chart && <button type="button" disabled={disabled} onClick={() => updateFilters(view.rating, null)}>Clear chart filter</button>}
        </div>
      )}
      {view?.invalidRatingCount > 0 && (
        <p className="notice" role="status">{view.invalidRatingCount} inspected {view.invalidRatingCount === 1 ? 'image has' : 'images have'} an invalid or unreadable rating; included only in Any.</p>
      )}
      {!result && !busy && <section className="empty"><h2>See how you shoot</h2><p>Select a folder to explore your camera, lens, aperture, and focal length.</p></section>}
      {result && result.inspectedCount === 0 && <section className="empty"><h2>No inspectable images</h2><p>No supported photos were found in this folder.</p></section>}
      {result && <AnalysisIssues issues={result.issues} />}
      {result && result.inspectedCount > 0 && view.matchingCount === 0 && (
        <section className="empty" role="status"><h2>No matching photos</h2><p>Change a rating or clear the chart filter to see more images.</p></section>
      )}
      {result && result.inspectedCount > 0 && (
        <div className="chart-grid" key={collectionVersion}>
          {distributions.filter((item) => equipmentTitles[item.kind]).map((item) => (
            <DistributionChart key={item.kind} title={equipmentTitles[item.kind]} distribution={item}
              selectedId={chart?.kind === item.kind ? chart.categoryId : null}
              onSelect={selectCategory} disabled={disabled} />
          ))}
          <ShootingCharts distributions={distributions} chart={chart} onSelect={selectCategory} disabled={disabled} />
        </div>
      )}
    </main>
  );
}
