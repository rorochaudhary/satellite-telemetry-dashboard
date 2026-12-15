import { useEffect, useState, useCallback } from 'react'
import './App.css'
import type { TelemetryData } from './types/types';
import { getTelemetry, deleteTelemetry } from './api/telemetry';
import { TelemetryForm } from './components/telemetryForm'

function App() {
  const [readings, setReadings] = useState<TelemetryData[]>([]);
  const [loading, setLoading] = useState<boolean>(true);
  const [error, setError] = useState<string | null>(null);
  const [deletingId, setDeletingId] = useState<number | null>(null);
  const [satelliteIdFilter, setSatelliteIdFilter] = useState<string>('');
  const [statusFilter, setStatusFilter] = useState<string>('');

  const refreshTelemetry = useCallback(async () => {
    setError(null);
    setLoading(true);
    try {
      const data = await getTelemetry(satelliteIdFilter, statusFilter);
      setReadings(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to refresh telemetry');
    } finally {
      setLoading(false);
    }
  }, [satelliteIdFilter, statusFilter]);

  useEffect(() => {
    let cancelled = false;

    async function loadOnMount() {
      setLoading(true);
      setError(null);
      try {
        const data = await getTelemetry(satelliteIdFilter, statusFilter);
        if (!cancelled) {
          setReadings(data);
        }
      } catch (err) {
        if (!cancelled) {
          setError(err instanceof Error ? err.message : 'Failed to load telemetry');
        }
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    }
    
    loadOnMount();

    return () => {
      cancelled = true;
    }
  }, [satelliteIdFilter, statusFilter])

  const handleDelete = async (id: number) => {
    setError(null);
    setDeletingId(id);
    try {
      await deleteTelemetry(id);
      await refreshTelemetry();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to delete telemetry');
    } finally {
      setDeletingId(null);
    }
  }

  return (
    <>
      <section id="center">
        <div className="mainArea">
          <h1>Satellite Telemetry</h1>
          <div className="filters" role="region" aria-label="Telemetry filters">
            <label>
              Satellite ID
              <input
                type="text"
                value={satelliteIdFilter}
                onChange={(e) => setSatelliteIdFilter(e.target.value)}
                placeholder="e.g. test-satellite-1"
              />
            </label>

            <label>
              Status
              <select
                value={statusFilter}
                onChange={(e) => setStatusFilter(e.target.value)}
              >
                <option value="">All statuses</option>
                <option value="healthy">healthy</option>
                <option value="degraded">degraded</option>
                <option value="offline">offline</option>
              </select>
            </label>

            <button
              type="button"
              onClick={() => {
                setSatelliteIdFilter('');
                setStatusFilter('');
              }}
              disabled={!satelliteIdFilter && !statusFilter}
            >
              Clear filters
            </button>
          </div>
          {loading && <p>Loading telemetry...</p>}
          {error && <p role="alert">Error: {error}</p>}
          {!loading && !error && (
            <table>
              <thead>
                <tr>
                  <th>Satellite Id</th>
                  <th>Timestamp</th>
                  <th>Altitude</th>
                  <th>Velocity</th>
                  <th>Status</th>
                  <th>Actions</th>
                </tr>
              </thead>
              <tbody>
                {readings.length === 0 ? (
                  <tr>
                    <td colSpan={6}>No telemetry records found.</td>
                  </tr>
                ) : (
                  readings.map((row, index) => (
                    <tr key={row.id ?? `${row.satelliteId}-${row.timestamp}-${index}`}>
                      <td>{row.satelliteId}</td>
                      <td>{row.timestamp}</td>
                      <td>{row.altitude}</td>
                      <td>{row.velocity}</td>
                      <td>{row.status}</td>
                      <td>
                        <button 
                        type="button" 
                        onClick={() => handleDelete(row.id)}
                        disabled={deletingId === row.id}>
                          {deletingId === row.id ? 'Deleting...' : 'Delete'}
                        </button>
                      </td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          )}
        </div>
        <div>
          <TelemetryForm onSuccess={refreshTelemetry}/>
        </div>
      </section>

      <div className="ticks"></div>

      <section id="next-steps">
      </section>

      <div className="ticks"></div>
      <section id="spacer"></section>
    </>
  )
}

export default App
