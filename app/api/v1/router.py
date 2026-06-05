from fastapi import APIRouter

from app.api.v1.routers import contact

router = APIRouter(prefix="/api/v1")
router.include_router(contact.router, tags=["contact"])