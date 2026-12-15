import React, { useState } from 'react';
import type { TelemetryFormState, TelemetryInput } from '../types/types.ts'
import { postTelemetry } from '../api/telemetry.ts';

interface TelemetryFormProps {
  onSuccess?: (created: TelemetryFormState) => void | Promise<void>;
}

export function TelemetryForm({ onSuccess }: TelemetryFormProps) {
  const now = new Date();
  const [formData, setFormData] = useState<TelemetryFormState>({
    satelliteId: 'SatelliteId',
    timestamp: now.toISOString(),
    altitude: 0,
    velocity: 0, 
    status: 'Optional Status'
  });
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [formError, setFormError] = useState<string | null>(null);

  const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const { name, value } = e.target;
    setFormData((prev) => ({ ...prev, [name]: value }));
  };

  const handleSubmit = async (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    setFormError(null);
    setIsSubmitting(true);

    const altitude = Number(formData.altitude);
    const velocity = Number(formData.velocity);

    if (!Number.isFinite(altitude) || !Number.isFinite(velocity)) {
        setFormError('Altitude and velocity must be valid numbers.')
        setIsSubmitting(false);
        return;
    }

    try {
        const payload: TelemetryInput = {
            satelliteId: formData.satelliteId,
            timestamp: formData.timestamp,
            altitude: altitude,
            velocity: velocity,
            status: formData.status
        }
        const created = await postTelemetry(payload);
        await onSuccess?.(created);
    } catch (err) {
        setFormError(err instanceof Error ? err.message : 'Failed to submit new telemetry');
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <form onSubmit={handleSubmit}>
        <label htmlFor="satelliteId">SatelliteId:</label>
        <input 
            id="satelliteId" 
            name="satelliteId" 
            value={formData.satelliteId}
            onChange={handleChange}
            required 
        />
        <br></br>
        <label htmlFor="timestamp">Timestamp:</label>
        <input 
            id="timestamp" 
            name="timestamp"
            value={formData.timestamp}
            onChange={handleChange}
            required 
        />
        <br></br>
        <label htmlFor="altitude">Altitude:</label>
        <input 
            id="altitude" 
            name="altitude"
            type="number" 
            value={formData.altitude}
            onChange={handleChange}
            required 
        />
        <br></br>
        <label htmlFor="velocity">Velocity:</label>
        <input 
            id="velocity" 
            name="velocity" 
            type="number" 
            value={formData.velocity}
            onChange={handleChange}
            required 
        />
        <br></br>
        <label htmlFor="status">Status:</label>
        <input 
            id="status" 
            name="status" 
            value={formData.status}
            onChange={handleChange}
        />
        <br></br>
        {formError && <p role="alert">Error: {formError}</p>}
        <button type="submit" disabled={isSubmitting}>
          {isSubmitting ? 'Submitting...' : 'Submit Telemetry'}
        </button>
    </form>
  );
}