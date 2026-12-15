import type {TelemetryData, TelemetryInput} from '../types/types';

var apiUrl: string = 'http://localhost:8080'

export async function getTelemetry(satelliteId = '', status = ''): Promise<TelemetryData[]> {
    const params = new URLSearchParams();
    if (satelliteId.trim() !== '') {
        params.set('satelliteId', satelliteId.trim());
    }
    if (status.trim() !== '') {
        params.set('status', status.trim());
    }

    const queryString = params.toString();
    const url = `${apiUrl}/telemetry${queryString ? `?${queryString}` : ''}`
    const response = await fetch(url, {
        headers: {
            Accept: 'application/json',
        },
    });

    if (!response.ok) {
        const rawBody = await response.text();
        throw new Error(`HTTP error! Status: ${response.status}, Message: ${rawBody}`);
    }

    return (await response.json()) as TelemetryData[];
}

export async function postTelemetry(input: TelemetryInput): Promise<TelemetryData>{
    if (input.satelliteId === "" || input.timestamp === "" || input.altitude < 0 || input.velocity < 0) {
        throw new Error(`Bad input! satelliteId must be present, timestamp must be present and ISO8601 compliant, altitude and velocity >= 0`);
    }
    const url = `${apiUrl}/telemetry`;
    const response = await fetch(url, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify(input)
    });
    if (!response.ok) {
        const responseBody = await response.text();
        throw new Error(`HTTP error! Status: ${response.status}, Message: ${responseBody}`);
    }
    return (await response.json()) as TelemetryData;
}

export async function deleteTelemetry(id: number): Promise<void> {
    if (!Number.isInteger(id) || id == null) {
        throw new Error(`Incorrect non-integer id, cannot delete`);
    }
    const url = `${apiUrl}/telemetry/${id}`;
    const response = await fetch(url, {
        method: 'DELETE',
    });
    if (!response.ok) {
        const body = await response.text();
        throw new Error(`HTTP error! Unable to delete. Message: ${body}`);
    }
    return;
}