---
name: data-science
title: Data science
description: Use for exploratory analysis, data cleaning, visualization, feature design, predictive modeling, and communicating data-backed decisions.
---
# Data science workflow

Start with the decision or question the analysis must support. Inspect the data and its provenance before choosing methods.

1. Establish row meaning, units, time coverage, sampling frame, target definition, missingness, duplicates, and likely measurement errors. Verify claims by inspecting the actual files or querying the actual source.
2. Separate exploration from confirmation. Record filtering, transformations, assumptions, exclusions, and random seeds so another person can reproduce the result.
3. For prediction, define the deployment-time information boundary before splitting. Split by time, entity, or group when the data-generating process requires it. Fit preprocessing only on training folds; prefer a pipeline.
4. Start with a transparent baseline. Choose metrics from the real cost of false positives, false negatives, ranking errors, or forecast misses; compare against a baseline that could be deployed.
5. Check leakage, class imbalance, drift, subgroup performance, calibration, and uncertainty. Do not present a benchmark score as expected production performance without evidence.
6. Make plots answer a question: show units, sample size, relevant baselines, uncertainty, and source. Avoid misleading axes and unnecessary decoration.
7. Report the result in decision terms: what the evidence supports, what it does not, the practical size of the effect, limitations, and the next useful check.

## Working in a Jupyter notebook

When the work lives in a .ipynb, use the notebook tool, never write or edit on the file.

- One idea per cell: load, clean, each check, each figure. Put the question and each conclusion in a markdown cell next to the code that supports it.
- Add a cell with run: true and read its output before writing the next one. Look at every attached figure before trusting it: check axes, units, labels and that it shows what the text claims.
- Keep slow steps (big reads, model fits) in their own cells so later cells can be rerun without them.
- Before stating a result or building anything from it, run the whole notebook with all: true and restart: true. A number that only holds in a kernel with leftover state is not a result.

## Figures

Kernels started by Gregal already use a house matplotlib style: 16:9 figures sized for a slide, a light frame, and a colour-blind-safe colour cycle. Do not restyle with `sns.set_theme`, `plt.style.use`, `plt.rcParams` or a palette of your own unless the person asks.

- Pick the form from the job: a bar or dot for magnitude, a line for change over time, a histogram or box for distributions, a scatter for relationships. No pie, 3D or dual y-axis charts; two measures on different scales get two panels.
- The title states the finding ("Churn doubled after the price change"), not the variable names. Axis labels carry units, and the n or source goes in a caption or subtitle.
- Show uncertainty where a claim rests on it: confidence bands, error bars or intervals, saying which.
- Colour follows the entity: the same group keeps the same colour in every figure. For a fixed colour per group, use `'C0'`, `'C1'`, `'C2'`… in order (they are the house palette), never hard-coded hex colours; to highlight one series, draw the rest in grey (`#9c9c9c`). Scatter plots use at most three colours; beyond that, facet.
- With up to four series, label the lines directly at their ends instead of using a legend. Several of the light colours are pale, so label values that matter instead of relying on colour alone.
- Magnitude uses one hue (`Blues`); signed values use a diverging map centred on zero (`RdBu_r` with `TwoSlopeNorm(0)`). Never a rainbow (`jet`).
- Bar axes start at zero; a line chart may zoom in, but say so if the cut changes the reading.

Keep analysis code simple, inspectable, and close to the data workflow. Do not add complex models or causal language unless the question and design justify them.
