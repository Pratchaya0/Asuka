import { useState, useEffect } from 'react';
import { useParams, Link } from 'react-router-dom';
import axios from 'axios';
import './VideoPlayer.css';

function VideoPlayer({ user }) {
  const { id } = useParams();
  const [video, setVideo] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    fetchVideo();
  }, [id]);

  const fetchVideo = async () => {
    try {
      const response = await axios.get(`/videos/${id}`);
      setVideo(response.data);
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to load video');
      console.error('Failed to fetch video:', err);
    } finally {
      setLoading(false);
    }
  };

  if (loading) {
    return <div className="loading">Loading video...</div>;
  }

  if (error) {
    return (
      <div className="error-container">
        <div className="error-message">{error}</div>
        <Link to="/" className="back-link">← Back to Videos</Link>
      </div>
    );
  }

  if (!video) {
    return (
      <div className="error-container">
        <div className="error-message">Video not found</div>
        <Link to="/" className="back-link">← Back to Videos</Link>
      </div>
    );
  }

  return (
    <div className="video-player-container">
      <Link to="/" className="back-button">← Back to Videos</Link>
      
      <div className="video-player">
        <div className="video-placeholder">
          <span>🎬</span>
          <p>Video Player Placeholder</p>
          <p className="video-player-title">{video.title}</p>
        </div>
      </div>

      <div className="video-details">
        <h1>{video.title}</h1>
        <p>{video.description}</p>
        <div className="video-meta-info">
          <span>Duration: {Math.floor(video.duration / 60)} minutes</span>
          <span className="status">Status: {video.status}</span>
          {video.created_at && (
            <span>Uploaded: {new Date(video.created_at).toLocaleDateString()}</span>
          )}
        </div>
      </div>
    </div>
  );
}

export default VideoPlayer;
