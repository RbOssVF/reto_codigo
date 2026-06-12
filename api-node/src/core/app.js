import express from "express";
import cors from "cors";
import router from "../routes/index.js";

const app = express();

app.use(cors());
app.use(express.json());

app.get("/", (req, res) => {
    res.json({ message: "API Node funcionando" });
});

app.use("/api", router);

export default app;
