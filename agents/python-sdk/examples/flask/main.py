"""Flask example"""

from flask import Flask, jsonify
from observer import ObserverClient, ObserverConfig
from observer.middleware.flask import observer_flask_middleware

# Create Observer client
config = ObserverConfig(
    ingest_url="http://localhost:8080",
    api_key="dev_api_key_insecure_change_in_production",
    service_name="flask-example",
    environment="development",
)

client = ObserverClient(config)

# Create Flask app
app = Flask(__name__)

# Add Observer middleware
observer_flask_middleware(app, client)

# Define routes
@app.route("/")
def root():
    return jsonify({"message": "Hello from Flask with Observer!"})

@app.route("/users/<int:user_id>")
def get_user(user_id):
    return jsonify({"user_id": user_id})

@app.route("/error")
def error():
    return jsonify({"error": "Something went wrong"}), 500

@app.route("/users", methods=["POST"])
def create_user():
    return jsonify({"message": "User created"}), 201

# Run with: python main.py
if __name__ == "__main__":
    try:
        app.run(host="0.0.0.0", port=3001)
    finally:
        client.close()
