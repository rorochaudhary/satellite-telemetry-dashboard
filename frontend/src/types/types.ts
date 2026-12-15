export interface TelemetryData {
    id: number,
    satelliteId: string,
    timestamp: string,
    altitude: number,
    velocity: number,
    status: string
}

export interface TelemetryInput {
    satelliteId: string,
    timestamp: string,
    altitude: number,
    velocity: number,
    status: string
}

export interface TelemetryFormState {
    satelliteId: string,
    timestamp: string,
    altitude: number,
    velocity: number,
    status: string
}