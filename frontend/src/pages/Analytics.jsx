import { useState, useEffect } from 'react';
import axios from 'axios';
import './Analytics.css';

function Analytics() {
  const [videoId, setVideoId] = useState('');
  const [stats, setStats] = useState(null);
  const [popular, setPopular] = useState([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    fetchPopularVideos();
  }, []);

  const fetchPopularVideos = async () => {
    try {
      const response = await axios.get('http://localhost:8084/api/v1/popular');
      setPopular(response.data);
    } catch (err) {
      console.error('Failed to fetch popular videos:', err);
    }
  };

  const fetchStats = async (e) => {
    e.preventDefault();
    if (!videoId) return;

    setLoading(true);
    setError('');

    try {
      const response = await axios.get(`http://localhost:8084/api/v1/stats/video/${videoId}`);
      setStats(response.data);
    } catch (err) {
      setError('Failed to fetch stats');
      console.error('Failed to fetch stats:', err);
    } finally {
      setLoading(false);
    }
  };

  const trackEvent = async (eventType, watchTime = 0) => {
    try {
      await axios.post('http://localhost:8084/api/v1/track', {
        video_id: videoId || 1,
        user_id: 1,
        event_type: eventType,
        watch_time: watchTime,
      });
      console.log('Event tracked:', eventType);
    } catch (err) {
      console.error('Failed to track event:', err);
    }
  };

  return (
    <div className="analytics-container">
      <h1>Analytics Dashboard</h1>

      {/* Track Events */}
      <div className="analytics-card">
        <h2>Track Events</h2>
        <div className="event-buttons">
          <button onClick={() => trackEvent('view')} className="event-btn view">
            Track View
          </button>
          <button onClick={() => trackEvent('play')} className="event-btn play">
            Track Play
          </button>
          <button onClick={() => trackEvent('pause')} className="event-btn pause">
            Track Pause
          </button>
          <button onClick={() => trackEvent('complete', 120)} className="event-btn complete">
            Track Complete
          </button>
        </div>
      </div>

      {/* Get Stats */}
      <div className="analytics-card">
        <h2>Video Statistics</h2>
        <form onSubmit={fetchStats} className="stats-form">
          <input
            type="number"
            placeholder="Video ID"
            value={videoId}
            onChange={(e) => setVideoId(e.target.value)}
            className="input-field"
          />
          <button type="submit" disabled={loading} className="submit-btn">
            {loading ? 'Loading...' : 'Get Stats'}
          </button>
        </form>

        {error && <div className="error-message">{error}</div>}

        {stats && (
          <div className="stats-result">
            <div className="stat-item">
              <span className="stat-label">Video ID:</span>
              <span className="stat-value">{stats.video_id}</span>
            </div>
            <div className="stat-item">
              <span className="stat-label">View Count:</span>
              <span className="stat-value">{stats.view_count}</span>
            </div>
            <div className="stat-item">
              <span className="stat-label">Total Watch Time:</span>
              <span className="stat-value">{stats.total_watch_time}s</span>
            </div>
          </div>
        )}
      </div>

      {/* Popular Videos */}
      <div className="analytics-card">
        <h2>Popular Videos</h2>
        {popular.length === 0 ? (
          <p className="empty-state">No analytics data yet.</p>
        ) : (
          <div className="popular-list">
            {popular.map((video, index) => (
              <div key={video.video_id} className="popular-item">
                <span className="rank">#{index + 1}</span>
                <span className="video-id">Video ID: {video.video_id}</span>
                <span className="view-count">{video.view_count} views</span>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}

export default Analytics;
