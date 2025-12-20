import React from 'react';

export const Settings: React.FC = () => {
    console.log("Settings component mounting");
    return (
        <div style={{ padding: 50, color: 'white' }}>
            <h1>Settings Page Debug</h1>
            <p>If you can see this, the routing works.</p>
        </div>
    );
};

export default Settings;
