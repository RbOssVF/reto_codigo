import { Router } from "express";
import * as statsController from "../controllers/stats.controller.js";

const router = Router();

router.post("/", statsController.calculate);

export default router;
