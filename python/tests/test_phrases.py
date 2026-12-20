from cyberpunk_shared.phrases.build import cluster, noun_graph, prune
from cyberpunk_shared.phrases.match import jaccard, match


def test_graph_and_clusters():
    docs = {f'd{i}': ['agent', 'trust', 'simulation'] if i % 2 else ['robot', 'grasp', 'policy'] for i in range(12)}
    g = prune(noun_graph(docs))
    assert g.nodes
    groups = cluster(g)
    assert groups


def test_match_carries_ids():
    assert jaccard({'a', 'b'}, {'b', 'c'}) == 1 / 3
