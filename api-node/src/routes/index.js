import { Router } from "express";
import statsRoutes from "./stats.routes.js";

const router = Router();

router.use("/stats", statsRoutes);

export default router;
