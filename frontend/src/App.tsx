import React, { useEffect, useState } from 'react';
import { MapContainer, TileLayer, GeoJSON } from 'react-leaflet';
import 'leaflet/dist/leaflet.css';

interface Race {
  id: number;
  name: string;
  region: string;
}

interface PrecinctResult {
  precinct_id: string;
  votes: number;
  geometry: string;
}

function App() {
  const [races, setRaces] = useState<Race[]>([]);
  const [selectedRace, setSelectedRace] = useState<number | null>(null);
  const [results, setResults] = useState<PrecinctResult[]>([]);

  useEffect(() => {
    fetch('http://localhost:8080/api/races')
      .then(res => res.json())
      .then(data => setRaces(data))
      .catch(err => console.error('Failed to fetch races', err));
  }, []);

  useEffect(() => {
    if (selectedRace) {
      fetch(`http://localhost:8080/api/results/${selectedRace}`)
        .then(res => res.json())
        .then(data => setResults(data))
        .catch(err => console.error('Failed to fetch results', err));
    }
  }, [selectedRace]);

  const getColor = (votes: number) => {
    return votes > 100 ? '#800026' :
           votes > 50  ? '#BD0026' :
           votes > 20  ? '#E31A1C' :
           votes > 10  ? '#FC4E2A' :
           votes > 5   ? '#FD8D3C' :
           votes > 0   ? '#FEB24C' :
                         '#3388ff'; // Default blue for no votes
  };

  const style = (feature: any) => {
    const precinctId = feature.properties.precinct_id;
    const res = results.find(r => r.precinct_id === precinctId);
    return {
      fillColor: getColor(res ? res.votes : 0),
      weight: 1,
      opacity: 1,
      color: 'white',
      fillOpacity: 0.7
    };
  };

  const geoJsonData = {
    type: 'FeatureCollection',
    features: results.map(r => ({
      type: 'Feature',
      properties: { precinct_id: r.precinct_id, votes: r.votes },
      geometry: JSON.parse(r.geometry)
    }))
  };

  return (
    <div style={{ height: '100vh', display: 'flex', flexDirection: 'column' }}>
      <header style={{ padding: '1rem', background: '#f0f0f0' }}>
        <h1>Election Results Viewer - Cook County 2026</h1>
        <select onChange={(e) => setSelectedRace(Number(e.target.value))} defaultValue="">
          <option value="" disabled>Select a Race</option>
          {races.map(race => (
            <option key={race.id} value={race.id}>{race.name} ({race.region})</option>
          ))}
        </select>
      </header>
      <div style={{ flex: 1 }}>
        <MapContainer center={[41.8781, -87.6298]} zoom={10} style={{ height: '100%', width: '100%' }}>
          <TileLayer
            url="https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png"
            attribution='&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors'
          />
          {results.length > 0 && (
            <GeoJSON 
              key={selectedRace} 
              data={geoJsonData as any} 
              style={style}
              onEachFeature={(feature, layer) => {
                layer.bindPopup(`Precinct: ${feature.properties.precinct_id}<br/>Votes: ${feature.properties.votes}`);
              }}
            />
          )}
        </MapContainer>
      </div>
    </div>
  );
}

export default App;
