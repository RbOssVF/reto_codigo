const EPSILON = 1e-10;

const isDiagonal = (matrix) => {
    for (let i = 0; i < matrix.length; i++) {
        for (let j = 0; j < matrix[i].length; j++) {
            if (i !== j && Math.abs(matrix[i][j]) > EPSILON) {
                return false;
            }
        }
    }
    return true;
};

const roundTo6 = (val) => Math.round(val * 1_000_000) / 1_000_000;

export const calculateStats = (q, r) => {
    const allValues = [...q.flat(), ...r.flat()];

    const max = Math.max(...allValues);
    const min = Math.min(...allValues);
    const sum = allValues.reduce((acc, val) => acc + val, 0);
    const average = sum / allValues.length;
    const hasDiagonalMatrix = isDiagonal(q) || isDiagonal(r);

    return {
        max: roundTo6(max),
        min: roundTo6(min),
        average: roundTo6(average),
        sum: roundTo6(sum),
        hasDiagonalMatrix,
    };
};