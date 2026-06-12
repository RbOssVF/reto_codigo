import app from "./core/app.js";
import config from "./core/config.js";
import { errorHandler } from "./core/errorHandler.js";

app.use(errorHandler);

app.listen(config.port, () => {
    console.log(`Servidor corriendo en puerto ${config.port}`);
});
