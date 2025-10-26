import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import axios from 'axios';
import './VideoUpload.css';

function VideoUpload({ user }) {
  const navigate = useNavigate();
  const [formData, setFormData] = useState({
    title: '',
    description: ''
  });
  const [file, setFile] = useState(null);
  const [uploading, setUploading] = useState(false);
  const [progress, setProgress] = useState(0);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');

  const handleChange = (e) => {
    setFormData({
      ...formData,
      [e.target.name]: e.target.value
    });
  };

  const handleFileChange = (e) => {
    const selectedFile = e.target.files[0];
    setFile(selectedFile);
    setError('');
    
    // Validate file size (5GB limit)
    if (selectedFile && selectedFile.size > 5 * 1024 * 1024 * 1024) {
      setError('File size must be less than 5GB');
      setFile(null);
    }
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');
    setSuccess('');
    setUploading(true);
    setProgress(0);

    const uploadData = new FormData();
    uploadData.append('video', file);
    uploadData.append('title', formData.title);

    try {
      const response = await axios.post('/upload', uploadData, {
        headers: {
          'Content-Type': 'multipart/form-data',
        },
        onUploadProgress: (progressEvent) => {
          const percentCompleted = Math.round(
            (progressEvent.loaded * 100) / progressEvent.total
          );
          setProgress(percentCompleted);
        },
      });
      
      setSuccess('Video uploaded successfully! Redirecting...');
      
      // Redirect after a short delay
      setTimeout(() => {
        navigate('/');
      }, 2000);
    } catch (err) {
      setError(err.response?.data?.error || 'Upload failed. Please try again.');
      console.error('Upload error:', err);
    } finally {
      setUploading(false);
    }
  };

  return (
    <div className="upload-container">
      <div className="upload-card">
        <h2>Upload Video</h2>
        
        {success && <div className="success-message">{success}</div>}
        {error && <div className="error-message">{error}</div>}
        
        <form onSubmit={handleSubmit}>
          <div className="form-group">
            <label>Title *</label>
            <input
              type="text"
              name="title"
              value={formData.title}
              onChange={handleChange}
              required
              placeholder="Enter video title"
            />
          </div>
          
          <div className="form-group">
            <label>Video File *</label>
            <input
              type="file"
              accept="video/*"
              onChange={handleFileChange}
              required
            />
            <small className="help-text">Maximum file size: 5GB</small>
          </div>
          
          {file && (
            <div className="file-info">
              <strong>Selected:</strong> {file.name}
              <br />
              <small>Size: {(file.size / 1024 / 1024).toFixed(2)} MB</small>
            </div>
          )}
          
          {uploading && (
            <div className="progress-container">
              <div className="progress-bar">
                <div className="progress-fill" style={{ width: `${progress}%` }}>
                  {progress}%
                </div>
              </div>
              <p className="progress-text">Uploading... Please wait</p>
            </div>
          )}
          
          <button type="submit" disabled={uploading || !file} className="upload-button">
            {uploading ? 'Uploading...' : 'Upload Video'}
          </button>
        </form>
      </div>
    </div>
  );
}

export default VideoUpload;
