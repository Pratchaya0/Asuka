import { useState, useEffect } from 'react';
import { Link } from 'react-router-dom';
import axios from 'axios';
import './VideoList.css';

function VideoList() {
  const [videos, setVideos] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    fetchVideos();
  }, []);

  const fetchVideos = async () => {
    try {
      const response = await axios.get('/videos');
      setVideos(response.data);
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to load videos');
      console.error('Failed to fetch videos:', err);
    } finally {
      setLoading(false);
    }
  };

  if (loading) {
    return <div className="loading">Loading videos...</div>;
  }

  if (error) {
    return (
      <div className="video-list-container">
        <div className="error-message">{error}</div>
        <button onClick={fetchVideos} className="retry-button">Retry</button>
      </div>
    );
  }

  return (
    <div className="video-list-container">
      <h1>Video Library</h1>
      {videos.length === 0 ? (
        <div className="empty-state">
          <p>No videos available yet.</p>
          <Link to="/upload" className="upload-link">Upload your first video</Link>
        </div>
      ) : (
        <div className="video-grid">
          {videos.map(video => (
            <Link key={video.id} to={`/video/${video.id}`} className="video-card">
              <div className="video-thumbnail">
                <span>📹</span>
              </div>
              <div className="video-info">
                <h3>{video.title}</h3>
                <p>{video.description}</p>
                <div className="video-meta">
                  <span>{Math.floor(video.duration / 60)} min</span>
                  <span className="status">{video.status}</span>
                </div>
              </div>
            </Link>
          ))}
        </div>
      )}
    </div>
  );
}

export default VideoList;
