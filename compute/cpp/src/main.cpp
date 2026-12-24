#include <cstdint>
#include <iostream>
#include <random>
#include <string>
#include <nlohmann/json.hpp>
using json=nlohmann::json;
int main(){
    json in;
    try{std::cin>>in;}catch(...){std::cerr<<"invalid JSON input\n";return 2;}
    if(in.value("type",std::string{})!="monte-carlo-pi"){std::cerr<<"unsupported workload\n";return 2;}
    const auto samples=in.value("samples",std::uint64_t{0});
    if(samples==0||samples>100000000ULL){std::cerr<<"samples outside permitted range\n";return 2;}
    std::mt19937_64 rng(in.value("seed",std::uint64_t{1}));
    std::uniform_real_distribution<double> u(0.0,1.0);
    std::uint64_t inside=0;
    for(std::uint64_t i=0;i<samples;++i){const double x=u(rng),y=u(rng);if(x*x+y*y<=1.0)++inside;}
    json out={{"task_id",in.value("task_id",std::string{})},{"samples",samples},{"inside",inside},{"pi_estimate",4.0*static_cast<double>(inside)/static_cast<double>(samples)}};
    std::cout<<out.dump()<<'\n';return 0;
}
