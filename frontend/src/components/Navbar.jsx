import { Link } from 'react-router-dom';
import './Navbar.css';

function Navbar({ user, onLogout }) {
  return (
    <nav className="navbar">
      <div className="navbar-container">
        <Link to="/" className="navbar-brand">
          VideoStream
        </Link>
        
        <div className="navbar-menu">
          {user ? (
            <>
              <Link to="/" className="navbar-link">Videos</Link>
              <Link to="/upload" className="navbar-link">Upload</Link>
              <Link to="/analytics" className="navbar-link">Analytics</Link>
              <span className="navbar-user">{user.username}</span>
              <button onClick={onLogout} className="navbar-button">Logout</button>
            </>
          ) : (
            <>
              <Link to="/login" className="navbar-link">Login</Link>
              <Link to="/register" className="navbar-button">Sign Up</Link>
            </>
          )}
        </div>
      </div>
    </nav>
  );
}

export default Navbar;
