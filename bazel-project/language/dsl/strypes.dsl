lib DummyLib:
    srcs dummy_lib.cpp
    hdrs dummy_lib.hpp

bin App:
    srcs main.cpp
    deps DummyLib