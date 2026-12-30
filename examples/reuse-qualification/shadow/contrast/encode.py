"""Optional local measurement adapter. No downloads, routing, labels or thresholds."""
import hashlib
import json
import os
import pathlib
import resource
import sys
import time

os.environ["HF_HUB_OFFLINE"] = "1"
os.environ["TOKENIZERS_PARALLELISM"] = "false"
import torch
import transformers as hf

torch.set_num_threads(3)
torch.set_num_interop_threads(1)
root = pathlib.Path(sys.argv[1])
# Only these two pinned revisions and safetensors, no remote custom code.
files = {
    "qa/config.json": "64fa58495a722d57609c22f199824bfe98c19be068136a70c268214a08cb8060",
    "qa/merges.txt": "1ce1664773c50f3e0cc8842619a93edc4624525b728b188a9e0be33b7726adc5",
    "qa/model.safetensors": "ac5db66fdcfecb400345d09787b71009d60805ef9883451071669cf951b5e2c7",
    "qa/special_tokens_map.json": "c611b1f7d416eb001ee4f293d903ea8c88e703463f1d403f1866a0352743fd00",
    "qa/tokenizer_config.json": "7a33226d4265e3989cc6341666af179d0cc710136f4059aae0dd8c0797cba556",
    "qa/vocab.json": "06b4d46c8e752d410213d9548eb27a54db70fda0319b6271fb8d59dead5e1cab",
    "nli/added_tokens.json": "a4b6bfe668f2b3cf6f0cd535e98a0663d2d0d4a4a15f13075ad3597d33985a23",
    "nli/config.json": "885d0dceae8fa5c136da9209121ec9eb11160488e840de3bc1f29353674e5712",
    "nli/model.safetensors": "ebc79588dd73ccfb6a3f6078519cfbf512c5305384c5ea1845bc71cd32216e86",
    "nli/special_tokens_map.json": "ed7c099c988dbb414b18a6980d20cb57b91b7cd119f6f6941eb364b0e892e712",
    "nli/spm.model": "c679fbf93643d19aab7ee10c0b99e460bdbc02fedf34b92b05af343b4af586fd",
    "nli/tokenizer.json": "5124ef2ead1a10a717703bc436de7f353da76d6340e4587719b42b1693707964",
    "nli/tokenizer_config.json": "f3eecd07c370ef0bf7dd3780d3cd68cf9c8b00c267e21a208ddcd8f82bfec1a6",
}
for name, want in files.items():
    with (root / name).open("rb") as f:
        if hashlib.file_digest(f, "sha256").hexdigest() != want:
            raise ValueError("model revision mismatch")


def load(name, cls):
    path = root / name
    options = dict(local_files_only=True, trust_remote_code=False)
    tok = hf.AutoTokenizer.from_pretrained(path, use_fast=True, **options)
    model = cls.from_pretrained(path, use_safetensors=True, **options).eval()
    return tok, model


qa_tok, qa = load("qa", hf.AutoModelForQuestionAnswering)
nli_tok, nli = load("nli", hf.AutoModelForSequenceClassification)
assert nli.config.id2label[1] == "entailment"


def read_pair(a, b, kind):
    start = time.perf_counter()
    extract = kind == "qa"
    tok = qa_tok if extract else nli_tok
    x = tok(a, b, return_offsets_mapping=extract, return_tensors="pt",
            truncation=False, padding=False)
    size = x.input_ids.shape[1]
    if size > 512:
        raise ValueError("over context, refuse truncation")
    if extract:
        offsets = x.pop("offset_mapping")[0].tolist()
        indices = [i for i, v in enumerate(x.sequence_ids()) if v == 1]
        out = qa(**x)
        left, right = out.start_logits[0], out.end_logits[0]
        # Max joint start + end, constrained to one ordered evidence interval.
        scores = left[:, None] + right[None, :]
        valid = torch.zeros_like(scores, dtype=torch.bool)
        valid[indices[0]:indices[-1]+1, indices[0]:indices[-1]+1] = True
        valid.triu_()
        i, j = divmod(int(scores.masked_fill(~valid, -torch.inf).argmax()), size)
        lo, hi = offsets[i][0], offsets[j][1]
        result = dict(Start=lo, End=hi, Score=round(float(scores[i,j]-scores[0,0]), 5))
    else:
        probs = nli(**x).logits[0].softmax(-1)
        result = dict(Score=round(float(probs[1]), 7))
    result.update(Tokens=size, US=max(1, round((time.perf_counter()-start)*1e6)))
    return result


def measure(case):
    e, src = case["Evidence"], case["Sources"]
    sources, targets = [], []
    for s in src:
        q, a = s["Q"], s["A"]
        sources.append([read_pair(e, a, "nli"), read_pair(q, e, "qa"),
                        read_pair(q, a, "qa")])
    for t in case["Targets"]:
        if t["State"] != "current":
            targets.append([])
            continue
        q = t["Q"]
        row = [read_pair(q, e, "qa")]
        for s in src:
            row.extend([read_pair(q, s["A"], "qa"), read_pair(q, s["Q"], "nli")])
        targets.append(row)
    return dict(ID=case["ID"], Sources=sources, Targets=targets,
                RSS=resource.getrusage(resource.RUSAGE_SELF).ru_maxrss)


with torch.inference_mode():
    print("ready", flush=True)
    for line in sys.stdin:
        data = json.loads(line)
        if "Pair" in data:
            pair = data["Pair"]
            result = dict(Value=read_pair(*pair),
                          RSS=resource.getrusage(resource.RUSAGE_SELF).ru_maxrss)
        else:
            result = measure(data)
        print(json.dumps(result, allow_nan=False), flush=True)
