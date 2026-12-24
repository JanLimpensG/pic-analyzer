import { useRef, useState } from 'react';
import { AnalyzeFolder, SelectFolder } from '../wailsjs/go/main/App';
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

/** Provides the local folder-selection and photo-statistics dashboard. */
export default function App() {
  const [result, setResult] = useState(null);
  const [collectionVersion, setCollectionVersion] = useState(0);
  const [busy, setBusy] = useState(false);
  const [activeFolder, setActiveFolder] = useState('');
  const [progress, setProgress] = useState(null);
  const [error, setError] = useState('');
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

  return (
    <main className="app-shell">
      <header className="header">
        <div>
          <p className="eyebrow">YOUR PHOTOGRAPHY, IN PERSPECTIVE</p>
          <h1>Pic Analyzer</h1>
          <p className="muted">Discover the patterns behind your photos.</p>
        </div>
        <button type="button" onClick={chooseFolder} disabled={busy}>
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
      {!result && !busy && <section className="empty"><h2>See how you shoot</h2><p>Select a folder to explore your camera, lens, aperture, and focal length.</p></section>}
      {result && result.inspectedCount === 0 && <section className="empty"><h2>No inspectable images</h2><p>No supported photos were found in this folder.</p></section>}
      {result && <AnalysisIssues issues={result.issues} />}
      {result && result.inspectedCount > 0 && (
        <div className="chart-grid" key={collectionVersion}>
          {result.distributions.filter((item) => equipmentTitles[item.kind]).map((item) => (
            <DistributionChart key={item.kind} title={equipmentTitles[item.kind]} distribution={item} />
          ))}
          <ShootingCharts distributions={result.distributions} />
        </div>
      )}
    </main>
  );
}
