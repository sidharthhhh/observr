"""FastAPI example"""

from fastapi import FastAPI
from observer import ObserverClient, ObserverConfig
from observer.middleware.fastapi import ObserverFastAPIMiddleware

# Create Observer client
config = ObserverConfig(
    ingest_url="http://localhost:8080",
    api_key="dev_api_key_insecure_change_in_production",
    service_name="fastapi-example",
    environment="development",
)

client = ObserverClient(config)

# Create FastAPI app
app = FastAPI()

# Add Observer middleware
app.add_middleware(ObserverFastAPIMiddleware, client=client)

# Define routes
@app.get("/")
async def root():
    return {"message": "Hello from FastAPI with Observer!"}

@app.get("/users/{user_id}")
async def get_user(user_id: int):
    return {"user_id": user_id}

@app.get("/error")
async def error():
    raise Exception("Something went wrong")

@app.post("/users")
async def create_user():
    return {"message": "User created"}

# Run with: uvicorn main:app --host 0.0.0.0 --port 3000
if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=3000)
