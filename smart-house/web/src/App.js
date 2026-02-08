import React, { useState, useEffect } from 'react';
import axios from 'axios';
import './App.css';

const API_URL = 'http://192.168.1.100:8080/api';

function App() {
  const [data, setData] = useState([]);
  const [current, setCurrent] = useState({ 
    temp: 0, 
    humidity: 0, 
    pressure: 0,
    current: 0,
    voltage: 0,
    power: 0
  });
  const [led, setLed] = useState(0);
  const [fan, setFan] = useState(0);

  useEffect(() => {
    fetchData();
    const interval = setInterval(fetchData, 5000);
    return () => clearInterval(interval);
  }, []);

  const fetchData = async () => {
    try {
      const response = await axios.get(`${API_URL}/data`);
      setData(response.data);
      if (response.data.length > 0) {
        setCurrent(response.data[0]);
      }
    } catch (error) {
      console.error('Ошибка загрузки данных:', error);
    }
  };

  const sendCommand = async (device, value) => {
    try {
      const cmd = { led: led, fan: fan };
      if (device === 'led') {
        cmd.led = value;
        setLed(value);
      } else if (device === 'fan') {
        cmd.fan = value;
        setFan(value);
      }
      await axios.post(`${API_URL}/commands`, cmd);
    } catch (error) {
      console.error('Ошибка отправки команды:', error);
    }
  };

  return (
    <div className="App">
      <header>
        <h1>Умный дом - Панель управления</h1>
      </header>

      <div className="dashboard">
        <div className="sensor-card">
          <h2>Температура</h2>
          <div className="value">{current.temp.toFixed(1)}°C</div>
        </div>

        <div className="sensor-card">
          <h2>Влажность</h2>
          <div className="value">{current.humidity.toFixed(1)}%</div>
        </div>

        <div className="sensor-card">
          <h2>Давление</h2>
          <div className="value">{current.pressure.toFixed(1)} гПа</div>
        </div>

        <div className="sensor-card">
          <h2>Ток</h2>
          <div className="value">{current.current.toFixed(2)} мА</div>
        </div>

        <div className="sensor-card">
          <h2>Напряжение</h2>
          <div className="value">{current.voltage.toFixed(2)} мВ</div>
        </div>

        <div className="sensor-card">
          <h2>Мощность</h2>
          <div className="value">{current.power.toFixed(2)} мВт</div>
        </div>
      </div>

      <div className="controls">
        <div className="control-card">
          <h3>Лампочка</h3>
          <button 
            onClick={() => sendCommand('led', led === 1 ? 0 : 1)}
            className={led === 1 ? 'active' : ''}
          >
            {led === 1 ? 'ВЫКЛ' : 'ВКЛ'}
          </button>
        </div>

        <div className="control-card">
          <h3>Вентилятор</h3>
          <button 
            onClick={() => sendCommand('fan', fan === 0 ? 4095 : 0)}
            className={fan > 0 ? 'active' : ''}
          >
            {fan > 0 ? 'ВЫКЛ' : 'ВКЛ'}
          </button>
          <div style={{marginTop: '10px', fontSize: '14px'}}>
            Скорость: {fan > 0 ? 'Макс' : 'Выкл'}
          </div>
        </div>
      </div>

      <div className="history">
        <h2>История (последние 10 записей)</h2>
        <table>
          <thead>
            <tr>
              <th>Время</th>
              <th>Температура</th>
              <th>Влажность</th>
              <th>Давление</th>
              <th>Ток</th>
              <th>Напряжение</th>
              <th>Мощность</th>
            </tr>
          </thead>
          <tbody>
            {data.slice(0, 10).map((item, idx) => (
              <tr key={idx}>
                <td>{new Date(item.time).toLocaleString()}</td>
                <td>{item.temp.toFixed(1)}°C</td>
                <td>{item.humidity.toFixed(1)}%</td>
                <td>{item.pressure.toFixed(1)} гПа</td>
                <td>{item.current.toFixed(2)} мА</td>
                <td>{item.voltage.toFixed(2)} мВ</td>
                <td>{item.power.toFixed(2)} мВт</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}

export default App;
